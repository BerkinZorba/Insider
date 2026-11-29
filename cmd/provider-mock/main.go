package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/BerkinZorba/Insider/internal/observability"
)

func main() {
	logger := observability.NewLogger(os.Stdout)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, logger); err != nil {
		logger.Error("mock provider stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger) error {
	shutdownTracing, err := observability.ConfigureTracing(ctx, "insider-provider-mock")
	if err != nil {
		return err
	}
	defer observability.ShutdownTracing(shutdownTracing, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /", observability.TraceHTTP("POST /", acceptNotification))
	server := &http.Server{
		Addr:              ":8081",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	done := make(chan error, 1)
	stop := context.AfterFunc(ctx, func() {
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		done <- server.Shutdown(shutdown)
	})
	err = server.ListenAndServe()
	if stop() {
		return err
	}
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	return errors.Join(err, <-done)
}

func acceptNotification(w http.ResponseWriter, _ *http.Request) {
	response := struct {
		MessageID string    `json:"messageId"`
		Status    string    `json:"status"`
		Timestamp time.Time `json:"timestamp"`
	}{
		MessageID: rand.Text(),
		Status:    "accepted",
		Timestamp: time.Now().UTC(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("write acceptance response: %v", err)
	}
}
