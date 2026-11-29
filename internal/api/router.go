package api

import (
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/observability"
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
	handle := func(pattern string, handler http.HandlerFunc) {
		mux.HandleFunc(pattern, observability.TraceHTTP(pattern, handler))
	}
	handle("POST /notifications", create.create)
	handle("POST /notifications/batches", create.createBatch)
	handle("POST /templates", withCorrelation(templates.create))
	handle("GET /notifications", withCorrelation(notifications.list))
	handle("GET /notifications/{id}", withCorrelation(notifications.notificationOperation(notificationRepository.Get)))
	handle("GET /notifications/batches/{batch_id}", withCorrelation(notifications.getBatchStatus))
	handle("POST /notifications/{id}/cancel", withCorrelation(notifications.notificationOperation(notificationRepository.Cancel)))
	handle("GET /dlq", withCorrelation(dlq.list))
	handle("POST /dlq/{id}/replay", withCorrelation(dlq.replay))
	handle("GET /notifications/{id}/status/ws", withCorrelation(live.serve))
	handle("GET /health", ops.health)
	handle("GET /metrics", ops.metrics)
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
