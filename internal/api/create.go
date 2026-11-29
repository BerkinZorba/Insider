package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"regexp"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/observability"
	"golang.org/x/text/encoding"
	"golang.org/x/text/transform"
)

const (
	maxCreateBytes = 128 << 20
	maxBatchItems  = 1000
	idempotencyKey = "Idempotency-Key"
)

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9._~-]{1,128}$`)

type createHandler struct {
	repository createRepository
	logger     *slog.Logger
}

type createPayload struct {
	decoder       *json.Decoder
	body          io.Reader
	key           string
	correlationID string
}

func (h createHandler) create(w http.ResponseWriter, r *http.Request) {
	payload, problem := parseCreateRequest(w, r)
	if problem != nil {
		writeProblem(w, problem)
		return
	}
	input, problem := decodeNotification(payload.decoder, "")
	if problem == nil {
		problem = payload.finish()
	}
	if problem != nil {
		writeProblem(w, problem)
		return
	}

	accepted, err := h.repository.Create(r.Context(), input, payload.key, payload.correlationID)
	if err != nil {
		writeProblem(w, createFailure(err))
		return
	}
	observability.NotificationLogger(h.logger, payload.correlationID, accepted.ID, input.Channel).
		Info("notification accepted", "outcome", "accepted")
	w.Header().Set("Location", "/notifications/"+accepted.ID)
	writeJSON(w, http.StatusAccepted, accepted)
}

func (h createHandler) createBatch(w http.ResponseWriter, r *http.Request) {
	payload, problem := parseCreateRequest(w, r)
	if problem != nil {
		writeProblem(w, problem)
		return
	}
	inputs, problem := decodeBatch(payload.decoder)
	if problem == nil {
		problem = payload.finish()
	}
	if problem != nil {
		writeProblem(w, problem)
		return
	}

	accepted, err := h.repository.CreateBatch(r.Context(), inputs, payload.key, payload.correlationID)
	if err != nil {
		writeProblem(w, createFailure(err))
		return
	}
	h.logger.Info("notification batch accepted", "correlation_id", payload.correlationID,
		"batch_id", accepted.BatchID, "outcome", "accepted")
	w.Header().Set("Location", "/notifications/batches/"+accepted.BatchID)
	writeJSON(w, http.StatusAccepted, accepted)
}

func parseCreateRequest(w http.ResponseWriter, r *http.Request) (createPayload, *requestProblem) {
	correlationID, problem := setCorrelationID(w, r)
	if problem != nil {
		return createPayload{}, problem
	}

	key, problem := requestID(r.Header, idempotencyKey)
	if problem != nil {
		return createPayload{}, problem
	}
	payload, problem := parseJSONPayload(w, r)
	payload.key, payload.correlationID = key, correlationID
	return payload, problem
}

func parseJSONPayload(w http.ResponseWriter, r *http.Request) (createPayload, *requestProblem) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" || len(r.Header.Values("Content-Type")) != 1 {
		return createPayload{}, &requestProblem{http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json", ""}
	}
	if r.ContentLength > maxCreateBytes {
		return createPayload{}, payloadTooLarge()
	}

	// encoding/json replaces invalid UTF-8 with U+FFFD. Check raw bytes
	// before decoding so a malformed request cannot change its content.
	body := transform.NewReader(http.MaxBytesReader(w, r.Body, maxCreateBytes), encoding.UTF8Validator)
	return createPayload{decoder: json.NewDecoder(body), body: body}, nil
}

func requestID(header http.Header, name string) (string, *requestProblem) {
	values := header.Values(name)
	switch {
	case len(values) == 0:
		return "", nil
	case len(values) == 1 && requestIDPattern.MatchString(values[0]):
		return values[0], nil
	default:
		return "", invalidRequest(name, "Header must contain one value of 1 to 128 characters using A-Z, a-z, 0-9, or ._~-")
	}
}

func (p createPayload) finish() *requestProblem {
	// Check trailing whitespace without growing the JSON decoder's buffer
	// to hold the rest of a large request.
	tail := io.MultiReader(p.decoder.Buffered(), p.body)
	var buffer [4096]byte
	for {
		n, err := tail.Read(buffer[:])
		if err != nil && err != io.EOF {
			return invalidBody("", err)
		}
		if len(bytes.Trim(buffer[:n], " \t\r\n")) > 0 {
			return invalidRequest("", "Unexpected data after JSON payload")
		}
		if err == io.EOF {
			return nil
		}
	}
}

func decodeNotification(decoder *json.Decoder, path string) (domain.CreateInput, *requestProblem) {
	var recipient, channel, content, priority, templateID string
	var scheduledAt *time.Time
	var variables map[string]string
	var contentSupplied bool
	fields := map[string]*string{"recipient": &recipient, "channel": &channel, "content": &content, "priority": &priority}
	fieldPath := func(name string) string {
		if path == "" {
			return name
		}
		return path + "." + name
	}
	problem := decodeObject(decoder, path, func(name string) *requestProblem {
		field := fieldPath(name)
		if name == "variables" {
			var problem *requestProblem
			variables, problem = decodeTemplateVariables(decoder, field)
			return problem
		}
		fieldValue, known := fields[name]
		if !known && name != "scheduled_at" && name != "template_id" {
			return invalidRequest(path, "Unknown notification field")
		}
		value, problem := decodeString(decoder, field)
		if problem != nil {
			return problem
		}
		switch name {
		case "scheduled_at":
			at, err := domain.ParseScheduledAt(value)
			if err != nil {
				return invalidRequest(field, "must be an RFC3339 timestamp")
			}
			scheduledAt = &at
		case "template_id":
			id, valid := canonicalUUID(value)
			if !valid {
				return invalidRequest(field, "Expected a UUID")
			}
			templateID = id
		default:
			*fieldValue = value
			if name == "content" {
				contentSupplied = true
			}
		}
		return nil
	})
	if problem != nil {
		return domain.CreateInput{}, problem
	}
	if templateID != "" && contentSupplied {
		return domain.CreateInput{}, invalidRequest(fieldPath("content"), "must be omitted with template_id")
	}

	input := domain.CreateInput{Recipient: recipient, Channel: domain.Channel(channel), Content: content,
		Priority: domain.Priority(priority), ScheduledAt: scheduledAt, TemplateID: templateID, Variables: variables}
	if err := domain.ValidateCreate(input); err != nil {
		var invalid *domain.ValidationError
		if errors.As(err, &invalid) {
			return domain.CreateInput{}, invalidRequest(fieldPath(invalid.Field), invalid.Message)
		}
		return domain.CreateInput{}, invalidRequest(path, "Invalid notification")
	}
	return input, nil
}

func decodeString(decoder *json.Decoder, field string) (string, *requestProblem) {
	token, err := decoder.Token()
	if err != nil {
		return "", invalidBody(field, err)
	}
	if value, ok := token.(string); ok {
		return value, nil
	}
	return "", invalidRequest(field, "Expected a JSON string")
}

func decodeBatch(decoder *json.Decoder) ([]domain.CreateInput, *requestProblem) {
	const field = "notifications"
	var inputs []domain.CreateInput
	if problem := decodeObject(decoder, "", func(name string) *requestProblem {
		if name != field {
			return invalidRequest("", "Unknown batch field")
		}
		if problem := expectDelimiter(decoder, '[', field); problem != nil {
			return problem
		}
		for decoder.More() {
			if len(inputs) == maxBatchItems {
				return invalidBatchSize()
			}
			input, problem := decodeNotification(decoder, fmt.Sprintf("notifications[%d]", len(inputs)))
			if problem != nil {
				return problem
			}
			inputs = append(inputs, input)
		}
		return expectDelimiter(decoder, ']', field)
	}); problem != nil {
		return nil, problem
	}
	if len(inputs) == 0 {
		return nil, invalidBatchSize()
	}
	return inputs, nil
}

func invalidBatchSize() *requestProblem {
	return invalidRequest("notifications", "Batch must contain 1 to 1000 notifications")
}

func decodeObject(decoder *json.Decoder, path string, decodeField func(string) *requestProblem) *requestProblem {
	if problem := expectDelimiter(decoder, '{', path); problem != nil {
		return problem
	}
	seen := make(map[string]bool)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return invalidBody(path, err)
		}
		name, ok := token.(string)
		if !ok || seen[name] {
			return invalidRequest(path, "Invalid or duplicate JSON field")
		}
		seen[name] = true
		if problem := decodeField(name); problem != nil {
			return problem
		}
	}
	return expectDelimiter(decoder, '}', path)
}

func expectDelimiter(decoder *json.Decoder, delimiter json.Delim, field string) *requestProblem {
	token, err := decoder.Token()
	if err != nil || token != delimiter {
		return invalidBody(field, err)
	}
	return nil
}
