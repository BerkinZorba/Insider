package repository

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/observability"
	"github.com/jackc/pgx/v5"
)

const replayOperation createOperation = "dlq_replay"

var (
	ErrReplayConflict = errors.New("notification cannot be replayed safely")
	ErrReplayKey      = errors.New("replay requires an idempotency key")
)

type DeadLetterCursor struct {
	DeadLetteredAt time.Time
	ID             string
}

type DeadLetterPage struct {
	Items []domain.Notification
	Next  *DeadLetterCursor
}

type AcceptedReplay struct {
	AcceptedNotification
	ReplayOf string `json:"replay_of"`
}

// ListDeadLetters seeks through the partial DLQ index in newest-first order.
func (p *Postgres) ListDeadLetters(ctx context.Context, after *DeadLetterCursor, limit int) (DeadLetterPage, error) {
	if limit < 1 || limit > 100 {
		return DeadLetterPage{}, ErrInvalidLimit
	}
	query := selectNotificationsSQL + " WHERE status = 'failed'"
	args := []any{limit + 1}
	if after != nil {
		query += " AND (dead_lettered_at, id) < ($2, $3)"
		args = append(args, after.DeadLetteredAt, after.ID)
	}
	query += " ORDER BY dead_lettered_at DESC, id DESC LIMIT $1"

	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return DeadLetterPage{}, fmt.Errorf("list dead letters: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Notification, error) {
		return scanNotification(row)
	})
	if err != nil {
		return DeadLetterPage{}, fmt.Errorf("read dead letter page: %w", err)
	}

	page := DeadLetterPage{Items: items}
	if len(items) > limit {
		page.Items = items[:limit:limit]
		last := items[limit-1]
		page.Next = &DeadLetterCursor{DeadLetteredAt: *last.DeadLetteredAt, ID: last.ID}
	}
	return page, nil
}

// ReplayDeadLetter accepts a fresh job from a known failed notification.
func (p *Postgres) ReplayDeadLetter(ctx context.Context, sourceID, key, correlationID string) (AcceptedReplay, error) {
	if key == "" {
		return AcceptedReplay{}, ErrReplayKey
	}
	hash := sha256.Sum256([]byte(sourceID))
	return createAtomically(ctx, p.pool, replayOperation, key, hash, func(ctx context.Context, tx pgx.Tx) (AcceptedReplay, string, error) {
		var status domain.Status
		var reason *string
		err := tx.QueryRow(ctx, `
			SELECT status, failure_reason FROM notifications WHERE id = $1 FOR UPDATE`, sourceID).Scan(&status, &reason)
		if errors.Is(err, pgx.ErrNoRows) {
			return AcceptedReplay{}, "", ErrNotFound
		}
		if err != nil {
			return AcceptedReplay{}, "", err
		}
		if status != domain.StatusFailed || reason == nil || *reason == unknownDelivery {
			return AcceptedReplay{}, "", ErrReplayConflict
		}

		result := AcceptedReplay{AcceptedNotification: AcceptedNotification{ID: newID()}, ReplayOf: sourceID}
		err = tx.QueryRow(ctx, `
			INSERT INTO notifications (id, recipient, channel, content, priority, correlation_id, replay_of, trace_parent)
			SELECT $1, n.recipient, n.channel, n.content, n.priority, $2, n.id, NULLIF($4, '')
			FROM notifications AS n
			WHERE n.id = $3 AND NOT EXISTS (
				SELECT 1 FROM delivery_attempts AS a WHERE a.notification_id = n.id
					AND (a.outcome IS NULL OR a.outcome IN ('unknown', 'accepted'))
			)
			RETURNING status, created_at`, result.ID, correlationID, sourceID, observability.TraceParent(ctx)).Scan(&result.Status, &result.CreatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return AcceptedReplay{}, "", ErrReplayConflict
		}
		return result, result.ID, err
	})
}
