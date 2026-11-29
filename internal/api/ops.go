package api

import (
	"context"
	"net/http"
	"time"

	"github.com/BerkinZorba/Insider/internal/observability"
)

const operationsTimeout = time.Second

type operationsHandler struct {
	repository notificationRepository
}

type healthResponse struct {
	Status string `json:"status"`
}

func (h operationsHandler) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), operationsTimeout)
	defer cancel()
	if h.repository == nil || h.repository.Ready(ctx) != nil {
		writeJSON(w, http.StatusServiceUnavailable, healthResponse{Status: "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

func (h operationsHandler) metrics(w http.ResponseWriter, r *http.Request) {
	if h.repository != nil {
		ctx, cancel := context.WithTimeout(r.Context(), operationsTimeout)
		defer cancel()
		depth, err := h.repository.QueueDepth(ctx)
		if renderErr := observability.WriteQueueMetrics(w, depth, err == nil); renderErr == nil {
			return
		}
	}
	_, _ = setCorrelationID(w, r)
	writeProblem(w, &requestProblem{http.StatusServiceUnavailable, "unavailable", "Metrics unavailable", ""})
}
