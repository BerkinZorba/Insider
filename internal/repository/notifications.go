package repository

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/observability"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrNotFound         = errors.New("resource not found")
	ErrInvalidBatchSize = errors.New("batch size must be between 1 and 1000")
	ErrInvalidLimit     = errors.New("list limit must be between 1 and 100")
)

// AcceptedNotification is the original acceptance snapshot for a single notification.
type AcceptedNotification struct {
	ID        string        `json:"id"`
	Status    domain.Status `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
}

// AcceptedBatch is the original acceptance snapshot with IDs in request order.
type AcceptedBatch struct {
	BatchID         string    `json:"batch_id"`
	NotificationIDs []string  `json:"notification_ids"`
	CreatedAt       time.Time `json:"created_at"`
}

type BatchState string

const (
	BatchInProgress BatchState = "in_progress"
	BatchCompleted  BatchState = "completed"
)

// BatchStatus summarizes the current status of the batch's notifications.
type BatchStatus struct {
	BatchID   string                `json:"batch_id"`
	Status    BatchState            `json:"status"`
	Total     int                   `json:"total"`
	Counts    map[domain.Status]int `json:"counts"`
	CreatedAt time.Time             `json:"created_at"`
}

// ListFilter combines optional predicates. Empty values omit a predicate.
type ListFilter struct {
	Status        domain.Status
	Channel       domain.Channel
	BatchID       string
	CreatedFrom   *time.Time
	CreatedBefore *time.Time
}

// ListCursor identifies the last row from a previous page.
type ListCursor struct {
	CreatedAt time.Time
	ID        string
}

type NotificationPage struct {
	Items []domain.Notification
	Next  *ListCursor
}

const insertNotificationSQL = `
	INSERT INTO notifications (id, batch_id, batch_position, recipient, channel, content, priority, correlation_id,
		status, scheduled_at, available_at, trace_parent)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8,
		(CASE WHEN $9::timestamptz IS NULL THEN 'pending' ELSE 'scheduled' END)::notification_status,
		$9, COALESCE($9, now()), NULLIF($10, ''))`

// Create accepts one notification and optionally saves its idempotency snapshot.
func (p *Postgres) Create(ctx context.Context, input domain.CreateInput, key, correlationID string) (AcceptedNotification, error) {
	var hash [sha256.Size]byte
	if key != "" {
		var err error
		hash, err = domain.HashCreate(input)
		if err != nil {
			return AcceptedNotification{}, fmt.Errorf("hash single request: %w", err)
		}
	}

	return createAtomically(ctx, p.pool, singleOperation, key, hash, func(ctx context.Context, tx pgx.Tx) (AcceptedNotification, string, error) {
		content, err := contentForInsert(ctx, tx, input, nil)
		if err != nil {
			return AcceptedNotification{}, "", err
		}
		var now time.Time
		due, err := scheduleForInsert(ctx, tx, input.ScheduledAt, &now)
		if err != nil {
			return AcceptedNotification{}, "", err
		}
		accepted := AcceptedNotification{ID: newID()}
		err = tx.QueryRow(ctx, insertNotificationSQL+" RETURNING status, created_at",
			accepted.ID, nil, nil, input.Recipient, input.Channel, content, input.Priority, correlationID, due, observability.TraceParent(ctx),
		).Scan(&accepted.Status, &accepted.CreatedAt)
		return accepted, accepted.ID, err
	})
}

// CreateBatch accepts a batch, its ordered members and its optional snapshot in one transaction.
func (p *Postgres) CreateBatch(ctx context.Context, inputs []domain.CreateInput, key, correlationID string) (AcceptedBatch, error) {
	if len(inputs) < 1 || len(inputs) > 1000 {
		return AcceptedBatch{}, ErrInvalidBatchSize
	}
	var hash [sha256.Size]byte
	if key != "" {
		var err error
		hash, err = domain.HashCreateBatch(inputs)
		if err != nil {
			return AcceptedBatch{}, fmt.Errorf("hash batch request: %w", err)
		}
	}

	return createAtomically(ctx, p.pool, batchOperation, key, hash, func(ctx context.Context, tx pgx.Tx) (AcceptedBatch, string, error) {
		accepted := AcceptedBatch{BatchID: newID(), NotificationIDs: make([]string, len(inputs))}
		err := tx.QueryRow(ctx, `
			INSERT INTO notification_batches (id, item_count, correlation_id)
			VALUES ($1, $2, $3) RETURNING created_at`, accepted.BatchID, len(inputs), correlationID).Scan(&accepted.CreatedAt)
		if err != nil {
			return AcceptedBatch{}, "", fmt.Errorf("insert batch: %w", err)
		}

		var inserts pgx.Batch
		var now time.Time
		templates := make(map[string]templateText)
		traceParent := observability.TraceParent(ctx)
		for i, input := range inputs {
			content, err := contentForInsert(ctx, tx, input, templates)
			if err != nil {
				return AcceptedBatch{}, "", batchFieldError(i, err)
			}
			due, err := scheduleForInsert(ctx, tx, input.ScheduledAt, &now)
			if err != nil {
				return AcceptedBatch{}, "", batchFieldError(i, err)
			}
			id := newID()
			accepted.NotificationIDs[i] = id
			inserts.Queue(insertNotificationSQL, id, accepted.BatchID, i+1,
				input.Recipient, input.Channel, content, input.Priority, correlationID, due, traceParent)
		}
		if err := tx.SendBatch(ctx, &inserts).Close(); err != nil {
			return AcceptedBatch{}, "", fmt.Errorf("insert batch members: %w", err)
		}
		return accepted, accepted.BatchID, nil
	})
}

func scheduleForInsert(ctx context.Context, tx pgx.Tx, at *time.Time, now *time.Time) (*time.Time, error) {
	if at == nil {
		return nil, nil
	}
	if now.IsZero() {
		if err := tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(now); err != nil {
			return nil, fmt.Errorf("read schedule clock: %w", err)
		}
	}
	if err := domain.ValidateSchedule(*at, *now); err != nil {
		return nil, err
	}
	due := domain.ScheduleForStorage(*at)
	return &due, nil
}

func batchFieldError(index int, err error) error {
	var invalid *domain.ValidationError
	if errors.As(err, &invalid) {
		return &domain.ValidationError{Field: fmt.Sprintf("notifications[%d].%s", index, invalid.Field), Message: invalid.Message}
	}
	return err
}

func newID() string {
	id := pgtype.UUID{Valid: true}
	rand.Read(id.Bytes[:])
	id.Bytes[6] = id.Bytes[6]&0x0f | 0x40 // UUID version 4
	id.Bytes[8] = id.Bytes[8]&0x3f | 0x80 // RFC 9562 variant
	return id.String()
}

const notificationColumnsSQL = `id, batch_id, batch_position, recipient, channel, content, priority, status, correlation_id,
		attempt_count, available_at, scheduled_at, lease_token, lease_expires_at, provider_message_id,
		failure_reason, dead_lettered_at, created_at, updated_at, replay_of, COALESCE(trace_parent, '')`

const selectNotificationsSQL = "SELECT " + notificationColumnsSQL + " FROM notifications"

// Get reads the current notification state.
func (p *Postgres) Get(ctx context.Context, id string) (domain.Notification, error) {
	result, err := scanNotification(p.pool.QueryRow(ctx, selectNotificationsSQL+" WHERE id = $1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Notification{}, ErrNotFound
	}
	if err != nil {
		return domain.Notification{}, fmt.Errorf("get notification: %w", err)
	}
	return result, nil
}

func scanNotification(row pgx.Row) (domain.Notification, error) {
	var n domain.Notification
	err := row.Scan(&n.ID, &n.BatchID, &n.BatchPosition, &n.Recipient, &n.Channel, &n.Content, &n.Priority,
		&n.Status, &n.CorrelationID, &n.AttemptCount, &n.AvailableAt, &n.ScheduledAt, &n.LeaseToken,
		&n.LeaseExpiresAt, &n.ProviderMessageID, &n.FailureReason, &n.DeadLetteredAt, &n.CreatedAt, &n.UpdatedAt, &n.ReplayOf, &n.TraceParent)
	return n, err
}

// GetBatch reads live per-status counts in one database snapshot.
func (p *Postgres) GetBatch(ctx context.Context, id string) (BatchStatus, error) {
	const query = `
		SELECT b.id, b.created_at, COALESCE((
			SELECT jsonb_object_agg(status, members) FROM (
				SELECT status, count(*) AS members FROM notifications WHERE batch_id = b.id GROUP BY status
			) grouped
		), '{}'::jsonb)
		FROM notification_batches b WHERE b.id = $1`

	result := BatchStatus{Status: BatchInProgress, Counts: map[domain.Status]int{
		domain.StatusPending: 0, domain.StatusScheduled: 0, domain.StatusQueued: 0,
		domain.StatusProcessing: 0, domain.StatusDelivered: 0, domain.StatusRetrying: 0,
		domain.StatusFailed: 0, domain.StatusCancelled: 0,
	}}
	var counts map[domain.Status]int
	err := p.pool.QueryRow(ctx, query, id).Scan(&result.BatchID, &result.CreatedAt, &counts)
	if errors.Is(err, pgx.ErrNoRows) {
		return BatchStatus{}, ErrNotFound
	}
	if err != nil {
		return BatchStatus{}, fmt.Errorf("get batch: %w", err)
	}
	for status, count := range counts {
		result.Counts[status] = count
		result.Total += count
	}
	terminal := result.Counts[domain.StatusDelivered] + result.Counts[domain.StatusFailed] + result.Counts[domain.StatusCancelled]
	if result.Total > 0 && terminal == result.Total {
		result.Status = BatchCompleted
	}
	return result, nil
}

// List returns matching notifications in descending creation time and UUID order.
func (p *Postgres) List(ctx context.Context, filter ListFilter, after *ListCursor, limit int) (NotificationPage, error) {
	if limit < 1 || limit > 100 {
		return NotificationPage{}, ErrInvalidLimit
	}
	var query strings.Builder
	query.WriteString(selectNotificationsSQL)
	query.WriteString(" WHERE TRUE")
	args := make([]any, 0, 8)
	add := func(format string, value any) {
		args = append(args, value)
		fmt.Fprintf(&query, format, len(args))
	}
	if filter.Status != "" {
		add(" AND status = $%d", filter.Status)
	}
	if filter.Channel != "" {
		add(" AND channel = $%d", filter.Channel)
	}
	if filter.BatchID != "" {
		add(" AND batch_id = $%d", filter.BatchID)
	}
	if filter.CreatedFrom != nil {
		add(" AND created_at >= $%d", ceilMicrosecond(*filter.CreatedFrom))
	}
	if filter.CreatedBefore != nil {
		add(" AND created_at < $%d", ceilMicrosecond(*filter.CreatedBefore))
	}
	if after != nil {
		args = append(args, after.CreatedAt, after.ID)
		fmt.Fprintf(&query, " AND (created_at, id) < ($%d, $%d)", len(args)-1, len(args))
	}
	add(" ORDER BY created_at DESC, id DESC LIMIT $%d", limit+1)

	rows, err := p.pool.Query(ctx, query.String(), args...)
	if err != nil {
		return NotificationPage{}, fmt.Errorf("list notifications: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Notification, error) {
		return scanNotification(row)
	})
	if err != nil {
		return NotificationPage{}, fmt.Errorf("read notification page: %w", err)
	}

	page := NotificationPage{Items: items}
	if len(items) > limit {
		page.Items = items[:limit:limit]
		last := items[limit-1]
		page.Next = &ListCursor{CreatedAt: last.CreatedAt, ID: last.ID}
	}
	return page, nil
}

// PostgreSQL stores timestamps to the microsecond. Ceiling preserves the
// comparison for both inclusive lower and exclusive upper bounds.
func ceilMicrosecond(t time.Time) time.Time {
	rounded := t.Truncate(time.Microsecond)
	if rounded.Before(t) {
		return rounded.Add(time.Microsecond)
	}
	return rounded
}
