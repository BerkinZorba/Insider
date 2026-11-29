package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/repository"
)

type templateRepository interface {
	CreateTemplate(ctx context.Context, name string, channel domain.Channel, body string) (repository.Template, error)
}

type templateHandler struct {
	repository templateRepository
}

func (h templateHandler) create(w http.ResponseWriter, r *http.Request) {
	payload, problem := parseJSONPayload(w, r)
	if problem != nil {
		writeProblem(w, problem)
		return
	}
	var name, channel, body string
	fields := map[string]*string{"name": &name, "channel": &channel, "body": &body}
	problem = decodeObject(payload.decoder, "", func(key string) *requestProblem {
		field, known := fields[key]
		if !known {
			return invalidRequest("", "Unknown template field")
		}
		value, problem := decodeString(payload.decoder, key)
		*field = value
		return problem
	})
	if problem == nil {
		problem = payload.finish()
	}
	if problem != nil {
		writeProblem(w, problem)
		return
	}
	template, err := h.repository.CreateTemplate(r.Context(), name, domain.Channel(channel), body)
	if errors.Is(err, repository.ErrTemplateNameConflict) {
		writeProblem(w, &requestProblem{http.StatusConflict, "template_name_conflict", "Template name already exists", "name"})
		return
	}
	if err != nil {
		writeProblem(w, createFailure(err))
		return
	}
	writeJSON(w, http.StatusCreated, template)
}

func decodeTemplateVariables(decoder *json.Decoder, field string) (map[string]string, *requestProblem) {
	values := make(map[string]string)
	problem := decodeObject(decoder, field, func(key string) *requestProblem {
		if !domain.ValidTemplateVariable(key) {
			return invalidRequest(field, "Expected variable names to match template placeholder syntax")
		}
		value, problem := decodeString(decoder, field)
		values[key] = value
		return problem
	})
	return values, problem
}
