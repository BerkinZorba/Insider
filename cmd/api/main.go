package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/BerkinZorba/Insider/internal/api"
	"github.com/BerkinZorba/Insider/internal/observability"
	"github.com/BerkinZorba/Insider/internal/repository"
)

func main() {
	logger := observability.NewLogger(os.Stdout)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, logger); err != nil {
		logger.Error("API stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger) error {
	shutdownTracing, err := observability.ConfigureTracing(ctx, "insider-api")
	if err != nil {
		return err
	}
	defer observability.ShutdownTracing(shutdownTracing, logger)

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL must be configured")
	}
	repo, err := repository.Open(ctx, databaseURL)
	if err != nil {
		return errors.New("could not configure PostgreSQL storage")
	}
	defer repo.Close()

	handler := api.NewHandler(api.Dependencies{Repository: repo, Logger: logger})
	server := &http.Server{
		Addr:              ":8080",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	serveDone := make(chan error, 1)
	go func() {
		err := server.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		serveDone <- err
	}()
	select {
	case err := <-serveDone:
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return errors.Join(err, handler.ShutdownLive(shutdown))
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		liveDone := make(chan error, 1)
		go func() { liveDone <- handler.ShutdownLive(shutdown) }()
		err := server.Shutdown(shutdown)
		if err != nil {
			_ = server.Close()
		}
		return errors.Join(err, <-serveDone, <-liveDone)
	}
}
