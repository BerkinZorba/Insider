package api

import (
	"context"
	"crypto/rand"
	"net/http"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/repository"
)

type createRepository interface {
	Create(ctx context.Context, input domain.CreateInput, key, correlationID string) (repository.AcceptedNotification, error)
	CreateBatch(ctx context.Context, inputs []domain.CreateInput, key, correlationID string) (repository.AcceptedBatch, error)
}

type notificationRepository interface {
	createRepository
	Get(ctx context.Context, id string) (domain.Notification, error)
	GetBatch(ctx context.Context, id string) (repository.BatchStatus, error)
	Cancel(ctx context.Context, id string) (domain.Notification, error)
	List(ctx context.Context, filter repository.ListFilter, after *repository.ListCursor, limit int) (repository.NotificationPage, error)
}

// Dependencies supplies the storage used by the HTTP routes.
type Dependencies struct {
	Repository notificationRepository
}

// NewHandler constructs the notification routes.
func NewHandler(deps Dependencies) http.Handler {
	create := createHandler{repository: deps.Repository}
	notifications := notificationHandler{repository: deps.Repository}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /notifications", create.create)
	mux.HandleFunc("POST /notifications/batches", create.createBatch)
	mux.HandleFunc("GET /notifications", withCorrelation(notifications.list))
	mux.HandleFunc("GET /notifications/{id}", withCorrelation(notifications.notificationOperation(notificationRepository.Get)))
	mux.HandleFunc("GET /notifications/batches/{batch_id}", withCorrelation(notifications.getBatchStatus))
	mux.HandleFunc("POST /notifications/{id}/cancel", withCorrelation(notifications.notificationOperation(notificationRepository.Cancel)))
	return mux
}

func withCorrelation(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, problem := setCorrelationID(w, r); problem != nil {
			writeProblem(w, problem)
			return
		}
		next(w, r)
	}
}

func setCorrelationID(w http.ResponseWriter, r *http.Request) (string, *requestProblem) {
	id, problem := requestID(r.Header, correlationHeader)
	if id == "" {
		id = rand.Text()
	}
	w.Header().Set(correlationHeader, id)
	return id, problem
}
