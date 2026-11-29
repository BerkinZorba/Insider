package api

import (
	"context"
	"net/http"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/repository"
)

type createRepository interface {
	Create(ctx context.Context, input domain.CreateInput, key, correlationID string) (repository.AcceptedNotification, error)
	CreateBatch(ctx context.Context, inputs []domain.CreateInput, key, correlationID string) (repository.AcceptedBatch, error)
}

// Dependencies supplies the storage used by the HTTP routes.
type Dependencies struct {
	Repository createRepository
}

// NewHandler constructs the notification routes.
func NewHandler(deps Dependencies) http.Handler {
	handler := createHandler{repository: deps.Repository}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /notifications", handler.create)
	mux.HandleFunc("POST /notifications/batches", handler.createBatch)
	return mux
}
