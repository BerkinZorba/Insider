package domain

import (
	"crypto/sha256"
	"encoding/json"
	"time"
)

// Keep the canonical representation independent of the public API encoding.
type canonicalNotification struct {
	Recipient   string            `json:"recipient"`
	Channel     Channel           `json:"channel"`
	Content     string            `json:"content"`
	Priority    Priority          `json:"priority"`
	ScheduledAt *time.Time        `json:"scheduled_at,omitempty"`
	TemplateID  string            `json:"template_id,omitempty"`
	Variables   map[string]string `json:"variables,omitempty"`
}

// HashCreate hashes the typed single-notification request.
func HashCreate(input CreateInput) ([sha256.Size]byte, error) {
	return hashCanonical(canonicalize(input))
}

// HashCreateBatch hashes the typed request in batch order. The JSON array
// also separates its hash from the single-notification object.
func HashCreateBatch(inputs []CreateInput) ([sha256.Size]byte, error) {
	batch := make([]canonicalNotification, len(inputs))
	for i, input := range inputs {
		batch[i] = canonicalize(input)
	}
	return hashCanonical(batch)
}

func canonicalize(input CreateInput) canonicalNotification {
	scheduledAt := input.ScheduledAt
	if scheduledAt != nil {
		utc := scheduledAt.UTC()
		scheduledAt = &utc
	}
	return canonicalNotification{
		Recipient: input.Recipient, Channel: input.Channel, Content: input.Content,
		Priority: input.Priority, ScheduledAt: scheduledAt, TemplateID: input.TemplateID, Variables: input.Variables,
	}
}

func hashCanonical(value any) ([sha256.Size]byte, error) {
	body, err := json.Marshal(value)
	if err != nil {
		return [sha256.Size]byte{}, err
	}
	return sha256.Sum256(body), nil
}
