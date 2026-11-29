package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/jackc/pgx/v5"
)

var ErrTemplateNameConflict = errors.New("template name already exists")

// Template is the stored definition returned when a template is created.
type Template struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Channel   domain.Channel `json:"channel"`
	Body      string         `json:"body"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// CreateTemplate stores a validated definition under a unique name.
func (p *Postgres) CreateTemplate(ctx context.Context, name string, channel domain.Channel, body string) (Template, error) {
	if err := domain.ValidateTemplate(name, channel, body); err != nil {
		return Template{}, err
	}
	const insert = `INSERT INTO templates (id, name, channel, body) VALUES ($1, $2, $3, $4)
		ON CONFLICT (name) DO NOTHING RETURNING created_at, updated_at`
	template := Template{ID: newID(), Name: name, Channel: channel, Body: body}
	err := p.pool.QueryRow(ctx, insert, template.ID, name, channel, body).Scan(&template.CreatedAt, &template.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Template{}, ErrTemplateNameConflict
	}
	if err != nil {
		return Template{}, fmt.Errorf("insert template: %w", err)
	}
	return template, nil
}

type templateText struct {
	channel domain.Channel
	body    string
}

// contentForInsert resolves each template once per batch. The transaction
// stores only rendered text and idempotent replays bypass this function.
func contentForInsert(ctx context.Context, tx pgx.Tx, input domain.CreateInput, templates map[string]templateText) (string, error) {
	if input.TemplateID == "" {
		return input.Content, nil
	}
	template, found := templates[input.TemplateID]
	if !found {
		err := tx.QueryRow(ctx, "SELECT channel, body FROM templates WHERE id = $1", input.TemplateID).Scan(&template.channel, &template.body)
		if errors.Is(err, pgx.ErrNoRows) {
			return "", &domain.ValidationError{Field: "template_id", Message: "template does not exist"}
		}
		if err != nil {
			return "", fmt.Errorf("read template: %w", err)
		}
		if templates != nil {
			templates[input.TemplateID] = template
		}
	}
	if template.channel != input.Channel {
		return "", &domain.ValidationError{Field: "template_id", Message: "template channel must match notification channel"}
	}
	return domain.RenderTemplate(input.Channel, template.body, input.Variables)
}
