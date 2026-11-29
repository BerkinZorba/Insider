package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/repository"
)

const correlationHeader = "X-Correlation-ID"

type requestProblem struct {
	status  int
	code    string
	message string
	field   string
}

type errorResponse struct {
	Code          string `json:"code"`
	Message       string `json:"message"`
	CorrelationID string `json:"correlation_id"`
	Field         string `json:"field,omitempty"`
}

func invalidRequest(field, message string) *requestProblem {
	return &requestProblem{http.StatusBadRequest, "invalid_request", message, field}
}

func payloadTooLarge() *requestProblem {
	return &requestProblem{http.StatusRequestEntityTooLarge, "payload_too_large", "Request body exceeds 128 MiB", ""}
}

func invalidBody(field string, err error) *requestProblem {
	var limitError *http.MaxBytesError
	if errors.As(err, &limitError) {
		return payloadTooLarge()
	}
	return invalidRequest(field, "Invalid JSON payload")
}

func createFailure(err error) *requestProblem {
	var invalid *domain.ValidationError
	switch {
	case errors.As(err, &invalid):
		return invalidRequest(invalid.Field, invalid.Message)
	case errors.Is(err, repository.ErrIdempotencyConflict):
		return &requestProblem{http.StatusConflict, "idempotency_conflict", "Idempotency key was used with different input", ""}
	case errors.Is(err, repository.ErrInvalidBatchSize):
		return invalidBatchSize()
	default:
		return storageUnavailable()
	}
}

func storageUnavailable() *requestProblem {
	return &requestProblem{http.StatusServiceUnavailable, "unavailable", "Notification storage unavailable", ""}
}

func writeProblem(w http.ResponseWriter, problem *requestProblem) {
	writeJSON(w, problem.status, errorResponse{
		Code:          problem.code,
		Message:       problem.message,
		CorrelationID: w.Header().Get(correlationHeader),
		Field:         problem.field,
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
