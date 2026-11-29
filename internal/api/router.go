package api

import (
	"context"
	"crypto/rand"
	"log/slog"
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
	templateRepository
	dlqRepository
	liveRepository
	Ready(context.Context) error
	QueueDepth(context.Context) (map[domain.Channel]int64, error)
	Get(ctx context.Context, id string) (domain.Notification, error)
	GetBatch(ctx context.Context, id string) (repository.BatchStatus, error)
	Cancel(ctx context.Context, id string) (domain.Notification, error)
	List(ctx context.Context, filter repository.ListFilter, after *repository.ListCursor, limit int) (repository.NotificationPage, error)
}

// Dependencies supplies the storage used by the HTTP routes.
type Dependencies struct {
	Repository notificationRepository
	Logger     *slog.Logger
}

// Handler serves the API and owns the lifecycle of upgraded connections.
type Handler struct {
	mux  *http.ServeMux
	live *liveHandler
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

// ShutdownLive closes upgraded connections and waits for their listeners to exit.
func (h *Handler) ShutdownLive(ctx context.Context) error {
	return h.live.shutdown(ctx)
}

// NewHandler constructs the notification and operations routes.
func NewHandler(deps Dependencies) *Handler {
	logger := deps.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	create := createHandler{repository: deps.Repository, logger: logger}
	templates := templateHandler{repository: deps.Repository}
	notifications := notificationHandler{repository: deps.Repository}
	dlq := dlqHandler{repository: deps.Repository}
	live := newLiveHandler(deps.Repository)
	ops := operationsHandler{repository: deps.Repository}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /notifications", create.create)
	mux.HandleFunc("POST /notifications/batches", create.createBatch)
	mux.HandleFunc("POST /templates", withCorrelation(templates.create))
	mux.HandleFunc("GET /notifications", withCorrelation(notifications.list))
	mux.HandleFunc("GET /notifications/{id}", withCorrelation(notifications.notificationOperation(notificationRepository.Get)))
	mux.HandleFunc("GET /notifications/batches/{batch_id}", withCorrelation(notifications.getBatchStatus))
	mux.HandleFunc("POST /notifications/{id}/cancel", withCorrelation(notifications.notificationOperation(notificationRepository.Cancel)))
	mux.HandleFunc("GET /dlq", withCorrelation(dlq.list))
	mux.HandleFunc("POST /dlq/{id}/replay", withCorrelation(dlq.replay))
	mux.HandleFunc("GET /notifications/{id}/status/ws", withCorrelation(live.serve))
	mux.HandleFunc("GET /health", ops.health)
	mux.HandleFunc("GET /metrics", ops.metrics)
	return &Handler{mux: mux, live: live}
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
