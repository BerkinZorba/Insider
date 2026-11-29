package api

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/repository"
)

var uuidPattern = regexp.MustCompile(`^[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}$`)

type notificationHandler struct {
	repository notificationRepository
}

type notificationResponse struct {
	ID                string          `json:"id"`
	BatchID           *string         `json:"batch_id,omitempty"`
	ReplayOf          *string         `json:"replay_of,omitempty"`
	Recipient         string          `json:"recipient"`
	Channel           domain.Channel  `json:"channel"`
	Content           string          `json:"content"`
	Priority          domain.Priority `json:"priority"`
	Status            domain.Status   `json:"status"`
	AttemptCount      int16           `json:"attempt_count"`
	ScheduledAt       *time.Time      `json:"scheduled_at,omitempty"`
	ProviderMessageID *string         `json:"provider_message_id,omitempty"`
	FailureReason     *string         `json:"failure_reason,omitempty"`
	DeadLetteredAt    *time.Time      `json:"dead_lettered_at,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

type notificationPageResponse struct {
	Items      []notificationResponse `json:"items"`
	NextCursor string                 `json:"next_cursor,omitempty"`
}

func publicNotification(n domain.Notification) notificationResponse {
	return notificationResponse{
		ID: n.ID, BatchID: n.BatchID, ReplayOf: n.ReplayOf, Recipient: n.Recipient, Channel: n.Channel, Content: n.Content,
		Priority: n.Priority, Status: n.Status, AttemptCount: n.AttemptCount, ScheduledAt: n.ScheduledAt, ProviderMessageID: n.ProviderMessageID,
		FailureReason: n.FailureReason, DeadLetteredAt: n.DeadLetteredAt, CreatedAt: n.CreatedAt, UpdatedAt: n.UpdatedAt,
	}
}

func (h notificationHandler) notificationOperation(operation func(notificationRepository, context.Context, string) (domain.Notification, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathUUID(w, r, "id")
		if !ok {
			return
		}
		n, err := operation(h.repository, r.Context(), id)
		if err != nil {
			writeProblem(w, notificationFailure(err))
			return
		}
		writeJSON(w, http.StatusOK, publicNotification(n))
	}
}

func (h notificationHandler) getBatchStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "batch_id")
	if !ok {
		return
	}
	batch, err := h.repository.GetBatch(r.Context(), id)
	if err != nil {
		writeProblem(w, notificationFailure(err))
		return
	}
	writeJSON(w, http.StatusOK, batch)
}

func (h notificationHandler) list(w http.ResponseWriter, r *http.Request) {
	request, problem := parseListRequest(r.URL.RawQuery)
	if problem != nil {
		writeProblem(w, problem)
		return
	}
	page, err := h.repository.List(r.Context(), request.filter, request.after, request.limit)
	if err != nil {
		writeProblem(w, notificationFailure(err))
		return
	}
	result := notificationPageResponse{Items: publicNotifications(page.Items)}
	if page.Next != nil {
		result.NextCursor = encodeListCursor(*page.Next, request.filter)
	}
	writeJSON(w, http.StatusOK, result)
}

func publicNotifications(items []domain.Notification) []notificationResponse {
	result := make([]notificationResponse, len(items))
	for i, n := range items {
		result[i] = publicNotification(n)
	}
	return result
}

func pathUUID(w http.ResponseWriter, r *http.Request, field string) (string, bool) {
	id, ok := canonicalUUID(r.PathValue(field))
	if !ok {
		writeProblem(w, invalidRequest(field, "Expected a UUID"))
	}
	return id, ok
}

func canonicalUUID(value string) (string, bool) {
	if !uuidPattern.MatchString(value) {
		return "", false
	}
	return strings.ToLower(value), true
}

func notificationFailure(err error) *requestProblem {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return &requestProblem{http.StatusNotFound, "not_found", "Resource not found", ""}
	case errors.Is(err, repository.ErrCancelConflict):
		return &requestProblem{http.StatusConflict, "illegal_state", "Notification cannot be cancelled in its current state", ""}
	default:
		return storageUnavailable()
	}
}
