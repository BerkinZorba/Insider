package api

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/BerkinZorba/Insider/internal/repository"
)

const deadLetterCursorScope = "failed:dead_lettered_at DESC,id DESC"

type dlqRepository interface {
	ListDeadLetters(context.Context, *repository.DeadLetterCursor, int) (repository.DeadLetterPage, error)
	ReplayDeadLetter(ctx context.Context, sourceID, key, correlationID string) (repository.AcceptedReplay, error)
}

type dlqHandler struct {
	repository dlqRepository
}

func (h dlqHandler) list(w http.ResponseWriter, r *http.Request) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		writeProblem(w, invalidRequest("", "Invalid query string"))
		return
	}
	for _, name := range []string{"limit", "cursor"} {
		if values, ok := query[name]; ok && (len(values) != 1 || values[0] == "") {
			writeProblem(w, invalidRequest(name, "Expected one nonempty query value"))
			return
		}
	}

	limit, problem := pageLimit(query.Get("limit"))
	if problem != nil {
		writeProblem(w, problem)
		return
	}
	var after *repository.DeadLetterCursor
	if raw := query.Get("cursor"); raw != "" {
		at, id, ok := decodePageCursor(raw, deadLetterCursorScope)
		if !ok {
			writeProblem(w, invalidRequest("cursor", "Invalid dead-letter cursor"))
			return
		}
		after = &repository.DeadLetterCursor{DeadLetteredAt: at, ID: id}
	}

	page, err := h.repository.ListDeadLetters(r.Context(), after, limit)
	if err != nil {
		writeProblem(w, storageUnavailable())
		return
	}
	result := notificationPageResponse{Items: publicNotifications(page.Items)}
	if page.Next != nil {
		result.NextCursor = encodePageCursor(page.Next.DeadLetteredAt, page.Next.ID, deadLetterCursorScope)
	}
	writeJSON(w, http.StatusOK, result)
}

func (h dlqHandler) replay(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(w, r, "id")
	if !ok {
		return
	}
	key, problem := requestID(r.Header, idempotencyKey)
	if problem != nil {
		writeProblem(w, problem)
		return
	}
	if key == "" {
		writeProblem(w, invalidRequest(idempotencyKey, "Replay requires an idempotency key"))
		return
	}

	result, err := h.repository.ReplayDeadLetter(r.Context(), id, key, w.Header().Get(correlationHeader))
	switch {
	case errors.Is(err, repository.ErrReplayConflict):
		writeProblem(w, &requestProblem{http.StatusConflict, "illegal_state", "Notification cannot be replayed safely", ""})
	case errors.Is(err, repository.ErrNotFound):
		writeProblem(w, notificationFailure(err))
	case err != nil:
		writeProblem(w, createFailure(err))
	default:
		w.Header().Set("Location", "/notifications/"+result.ID)
		writeJSON(w, http.StatusAccepted, result)
	}
}
