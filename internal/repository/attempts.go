package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/observability"
	"github.com/jackc/pgx/v5"
)

const attemptLeaseMinimum = domain.AttemptTimeout + time.Second
const unknownDelivery = "delivery_unknown"

var readCommitted = pgx.TxOptions{IsoLevel: pgx.ReadCommitted}

// BeginAttempt records the first attempt for a claim and consumes one attempt
// from its notification. The lease must cover the maximum send time plus a margin.
func (p *Postgres) BeginAttempt(ctx context.Context, claim domain.Claim) (_ domain.Attempt, resultErr error) {
	ctx, span := observability.StartDBSpan(ctx, "postgres.begin_attempt")
	defer func() { observability.EndDBSpan(span, resultErr) }()

	const increment = `
		UPDATE notifications
		SET attempt_count = attempt_count + 1, updated_at = clock_timestamp()
		WHERE id = $1 AND lease_token = $2
			AND lease_expires_at > clock_timestamp() + $3::bigint * interval '1 microsecond'
			AND attempt_count < $4
			AND NOT EXISTS (SELECT 1 FROM delivery_attempts WHERE lease_token = $2)
		RETURNING attempt_count`
	const insert = `
		INSERT INTO delivery_attempts (notification_id, attempt_no, lease_token, started_at)
		VALUES ($1, $2, $3, clock_timestamp())
		RETURNING started_at`

	a := domain.Attempt{NotificationID: claim.Notification.ID, LeaseToken: claim.Token}
	err := pgx.BeginTxFunc(ctx, p.pool, readCommitted, func(tx pgx.Tx) error {
		if err := lockClaim(ctx, tx, claim); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, increment, a.NotificationID, a.LeaseToken, attemptLeaseMinimum.Microseconds(), domain.MaxAttempts).Scan(&a.Number)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrStaleClaim
		}
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx, insert, a.NotificationID, a.Number, a.LeaseToken).Scan(&a.StartedAt)
	})
	if err != nil {
		return domain.Attempt{}, fmt.Errorf("begin attempt: %w", err)
	}
	return a, nil
}

// FinishAttempt persists the notification state and attempt outcome atomically.
// nextAt is the DB-clock time of the next retry, when another attempt is allowed.
func (p *Postgres) FinishAttempt(ctx context.Context, claim domain.Claim, attempt domain.Attempt, result domain.AttemptResult, nextAt time.Time) (resultErr error) {
	ctx, span := observability.StartDBSpan(ctx, "postgres.finish_attempt")
	defer func() { observability.EndDBSpan(span, resultErr) }()

	if attempt.NotificationID != claim.Notification.ID || attempt.LeaseToken != claim.Token {
		return ErrStaleClaim
	}
	state, reason := attemptDestination(attempt, result)
	if state == "" {
		return errors.New("invalid delivery attempt outcome")
	}
	var retryAt *time.Time
	if state == domain.StatusRetrying {
		if nextAt.IsZero() {
			return errors.New("retrying attempt requires next availability")
		}
		retryAt = &nextAt
	}

	const transition = `
		UPDATE notifications SET status = $4::notification_status,
			provider_message_id = CASE WHEN $4::notification_status = 'delivered' THEN NULLIF($5::text, '') END,
			available_at = COALESCE($6::timestamptz, available_at),
			failure_reason = NULLIF($7::text, ''),
			dead_lettered_at = CASE WHEN $4::notification_status = 'failed' THEN clock_timestamp() END,
			lease_token = NULL, lease_expires_at = NULL, updated_at = clock_timestamp()
		WHERE id = $1 AND lease_token = $2 AND attempt_count = $3
			AND lease_expires_at > clock_timestamp()`
	const finish = `
		UPDATE delivery_attempts
		SET finished_at = clock_timestamp(), outcome = $4,
			http_status = NULLIF($5::smallint, 0), error_code = NULLIF($6::text, '')
		WHERE notification_id = $1 AND attempt_no = $2 AND lease_token = $3 AND finished_at IS NULL`

	err := pgx.BeginTxFunc(ctx, p.pool, readCommitted, func(tx pgx.Tx) error {
		if err := lockClaim(ctx, tx, claim); err != nil {
			return err
		}
		if err := execFenced(ctx, tx, transition, attempt.NotificationID, attempt.LeaseToken, attempt.Number,
			state, result.ProviderMessageID, retryAt, reason); err != nil {
			return err
		}
		return execFenced(ctx, tx, finish, attempt.NotificationID, attempt.Number, attempt.LeaseToken,
			result.Outcome, result.HTTPStatus, result.ErrorCode)
	})
	if err != nil {
		return fmt.Errorf("finish attempt: %w", err)
	}
	return nil
}

func attemptDestination(a domain.Attempt, result domain.AttemptResult) (domain.Status, string) {
	switch result.Outcome {
	case domain.OutcomeAccepted:
		return domain.StatusDelivered, ""
	case domain.OutcomeTransient:
		if a.Number < domain.MaxAttempts {
			return domain.StatusRetrying, ""
		}
		return domain.StatusFailed, "attempts_exhausted"
	case domain.OutcomePermanent:
		if result.ErrorCode != "" {
			return domain.StatusFailed, result.ErrorCode
		}
		return domain.StatusFailed, "provider_rejected"
	case domain.OutcomeUnknown:
		return domain.StatusFailed, unknownDelivery
	default:
		return "", ""
	}
}

// ReleaseClaim returns a live lease to the queue when admission stopped before
// any attempt was recorded. An uncertain attempt commit stays under the lease.
func (p *Postgres) ReleaseClaim(ctx context.Context, claim domain.Claim) error {
	const release = `
		UPDATE notifications SET status = 'queued', lease_token = NULL, lease_expires_at = NULL,
			updated_at = clock_timestamp()
		WHERE id = $1 AND lease_token = $2 AND lease_expires_at > clock_timestamp()
			AND NOT EXISTS (SELECT 1 FROM delivery_attempts WHERE lease_token = $2)`
	err := pgx.BeginTxFunc(ctx, p.pool, readCommitted, func(tx pgx.Tx) error {
		if err := lockClaim(ctx, tx, claim); err != nil {
			return err
		}
		return execFenced(ctx, tx, release, claim.Notification.ID, claim.Token)
	})
	if err != nil {
		return fmt.Errorf("release claim: %w", err)
	}
	return nil
}

// SweepExpired releases unstarted leases and quarantines unfinished attempts.
func (p *Postgres) SweepExpired(ctx context.Context, limit int) (int, error) {
	if limit <= 0 {
		return 0, nil
	}
	const pick = `
		SELECT id FROM notifications
		WHERE status = 'processing' AND lease_expires_at <= statement_timestamp()
		ORDER BY lease_expires_at, id
		LIMIT $1 FOR UPDATE SKIP LOCKED`
	const recover = `
		WITH expired AS (
			SELECT id, lease_token FROM notifications WHERE id = ANY($1::uuid[])
		), quarantined AS (
			UPDATE delivery_attempts AS a
			SET finished_at = statement_timestamp(), outcome = 'unknown', error_code = $2::text
			FROM expired AS e
			WHERE a.notification_id = e.id AND a.lease_token = e.lease_token AND a.finished_at IS NULL
			RETURNING a.notification_id
		)
		UPDATE notifications AS n
		SET status = CASE WHEN q.notification_id IS NULL THEN 'queued' ELSE 'failed' END::notification_status,
			failure_reason = CASE WHEN q.notification_id IS NOT NULL THEN $2::text END,
			dead_lettered_at = CASE WHEN q.notification_id IS NOT NULL THEN statement_timestamp() END,
			lease_token = NULL, lease_expires_at = NULL, updated_at = statement_timestamp()
		FROM expired AS e LEFT JOIN quarantined AS q ON q.notification_id = e.id
		WHERE n.id = e.id`

	var recovered int
	err := pgx.BeginTxFunc(ctx, p.pool, readCommitted, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, pick, limit)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil || len(ids) == 0 {
			return err
		}
		// Read attempts from a fresh snapshot after locking the notifications.
		tag, err := tx.Exec(ctx, recover, ids, unknownDelivery)
		recovered = int(tag.RowsAffected())
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("sweep expired claims: %w", err)
	}
	return recovered, nil
}

// DatabaseTime supplies the same clock used to decide when a retry is due.
func (p *Postgres) DatabaseTime(ctx context.Context) (time.Time, error) {
	var now time.Time
	err := p.pool.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&now)
	return now, err
}

// Lock the notification before changing any attempt, in the same order as sweeping.
func lockClaim(ctx context.Context, tx pgx.Tx, claim domain.Claim) error {
	if claim.Notification.ID == "" || claim.Token == "" {
		return ErrStaleClaim
	}
	const query = `
		SELECT 1 FROM notifications
		WHERE id = $1 AND status = 'processing' AND lease_token = $2
		FOR UPDATE`
	var match int
	err := tx.QueryRow(ctx, query, claim.Notification.ID, claim.Token).Scan(&match)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrStaleClaim
	}
	return err
}

func execFenced(ctx context.Context, tx pgx.Tx, query string, args ...any) error {
	tag, err := tx.Exec(ctx, query, args...)
	if err == nil && tag.RowsAffected() != 1 {
		return ErrStaleClaim
	}
	return err
}
