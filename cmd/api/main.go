package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/BerkinZorba/Insider/internal/api"
	"github.com/BerkinZorba/Insider/internal/repository"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL must be configured")
	}
	repo, err := repository.Open(context.Background(), databaseURL)
	if err != nil {
		return errors.New("could not configure PostgreSQL storage")
	}
	defer repo.Close()

	server := &http.Server{
		Addr:              ":8080",
		Handler:           api.NewHandler(api.Dependencies{Repository: repo}),
		ReadHeaderTimeout: 5 * time.Second,
	}
	return server.ListenAndServe()
}
