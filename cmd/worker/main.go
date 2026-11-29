package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/BerkinZorba/Insider/internal/delivery"
	"github.com/BerkinZorba/Insider/internal/observability"
	"github.com/BerkinZorba/Insider/internal/queue"
	"github.com/BerkinZorba/Insider/internal/ratelimit"
	"github.com/BerkinZorba/Insider/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	logger := observability.NewLogger(os.Stdout)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, logger); err != nil {
		logger.Error("worker stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger) (runErr error) {
	shutdownTracing, err := observability.ConfigureTracing(ctx, "insider-worker")
	if err != nil {
		return err
	}
	defer observability.ShutdownTracing(shutdownTracing, logger)

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL must be configured")
	}
	webhook, err := delivery.NewWebhook(os.Getenv("PROVIDER_URL"))
	if err != nil {
		return err
	}
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return errors.New("invalid DATABASE_URL")
	}
	// Advisory sessions must leave the repository's connections free to record attempts.
	config.MaxConns = 3
	config.MinConns = min(config.MinConns, config.MaxConns)
	config.MinIdleConns = min(config.MinIdleConns, config.MaxConns)

	startup, cancelStartup := context.WithTimeout(ctx, 5*time.Second)
	defer cancelStartup()
	repo, err := repository.Open(startup, dsn)
	if err != nil {
		return errors.New("could not configure PostgreSQL storage")
	}
	defer func() {
		if !errors.Is(runErr, queue.ErrShutdownTimeout) {
			repo.Close()
		}
	}()
	if err := repo.Ready(startup); err != nil {
		return errors.New("PostgreSQL readiness check failed")
	}
	pool, err := pgxpool.NewWithConfig(startup, config)
	if err != nil {
		return errors.New("could not configure PostgreSQL rate limiter")
	}
	defer func() {
		if !errors.Is(runErr, queue.ErrShutdownTimeout) {
			pool.Close()
		}
	}()
	cancelStartup()

	worker := queue.NewWorker(repo, ratelimit.NewPostgres(pool), webhook, logger)
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", worker.MetricsHandler())
	server := &http.Server{
		Addr:              ":9091",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("listen on worker HTTP port: %w", err)
	}
	lifetime, stop := context.WithCancel(ctx)
	defer stop()
	stopHTTP := context.AfterFunc(lifetime, func() { _ = server.Close() })
	defer stopHTTP()

	serveDone := make(chan error, 1)
	go func() {
		err := server.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		serveDone <- err
		stop()
	}()
	err = worker.Run(lifetime)
	_ = server.Close()
	return errors.Join(err, <-serveDone)
}
