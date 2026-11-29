package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/jackc/pgx/v5"
)

var (
	ErrNoClaim        = errors.New("no eligible notification to claim")
	ErrStaleClaim     = errors.New("notification claim is stale")
	ErrCancelConflict = errors.New("notification cannot be cancelled in its current state")
)

const preClaimStatusesSQL = "('pending', 'queued', 'retrying', 'scheduled')"
const eligibleForClaimSQL = "status IN " + preClaimStatusesSQL + " AND available_at <= statement_timestamp()"

// Claim leases the highest-priority due, unlocked notification in a channel.
func (p *Postgres) Claim(ctx context.Context, channel domain.Channel) (domain.Claim, error) {
	const pick = `
		SELECT id, status FROM notifications
		WHERE channel = $1 AND ` + eligibleForClaimSQL + `
		ORDER BY priority DESC, available_at, id
		LIMIT 1 FOR UPDATE SKIP LOCKED`
	const promote = "UPDATE notifications SET status = 'queued' WHERE id = $1"
	const lease = `
		UPDATE notifications
		SET status = 'processing', lease_token = $2,
			lease_expires_at = statement_timestamp() + interval '15 seconds',
			updated_at = statement_timestamp()
		WHERE id = $1
		RETURNING ` + notificationColumnsSQL

	var n domain.Notification
	err := pgx.BeginTxFunc(ctx, p.pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		var id string
		var status domain.Status
		err := tx.QueryRow(ctx, pick, channel).Scan(&id, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoClaim
		}
		if err != nil {
			return err
		}
		if status != domain.StatusQueued {
			if _, err := tx.Exec(ctx, promote, id); err != nil {
				return err
			}
		}
		n, err = scanNotification(tx.QueryRow(ctx, lease, id, newID()))
		return err
	})
	if errors.Is(err, ErrNoClaim) {
		return domain.Claim{}, ErrNoClaim
	}
	if err != nil {
		return domain.Claim{}, fmt.Errorf("claim notification: %w", err)
	}
	return domain.Claim{Notification: n, Token: *n.LeaseToken, ExpiresAt: *n.LeaseExpiresAt}, nil
}

// ValidateClaim checks current lease ownership. A write must check the same
// fence inside its own transaction.
func (p *Postgres) ValidateClaim(ctx context.Context, claim domain.Claim) error {
	if claim.Notification.ID == "" || claim.Token == "" {
		return ErrStaleClaim
	}
	const query = `
		SELECT 1 FROM notifications
		WHERE id = $1 AND status = 'processing' AND lease_token = $2
			AND lease_expires_at > clock_timestamp()`
	var match int
	err := p.pool.QueryRow(ctx, query, claim.Notification.ID, claim.Token).Scan(&match)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrStaleClaim
	}
	if err != nil {
		return fmt.Errorf("validate notification claim: %w", err)
	}
	return nil
}

// Cancel transitions an unclaimed notification to cancelled, or returns its
// existing cancelled state on a repeated call.
func (p *Postgres) Cancel(ctx context.Context, id string) (domain.Notification, error) {
	const query = `
		UPDATE notifications
		SET status = 'cancelled', updated_at = statement_timestamp()
		WHERE id = $1 AND status IN ` + preClaimStatusesSQL + `
		RETURNING ` + notificationColumnsSQL
	n, err := scanNotification(p.pool.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		// Use a fresh snapshot after waiting for a competing claim or cancel.
		n, err = p.Get(ctx, id)
		if err == nil && n.Status != domain.StatusCancelled {
			return domain.Notification{}, ErrCancelConflict
		}
	}
	if err != nil {
		return domain.Notification{}, fmt.Errorf("cancel notification: %w", err)
	}
	return n, nil
}

// QueueDepth counts work currently eligible for claim in one database snapshot.
func (p *Postgres) QueueDepth(ctx context.Context) (map[domain.Channel]int64, error) {
	const query = `
		SELECT channel, count(*) FROM notifications
		WHERE ` + eligibleForClaimSQL + `
		GROUP BY channel`
	rows, err := p.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query queue depth: %w", err)
	}
	depth := make(map[domain.Channel]int64)
	var channel domain.Channel
	var count int64
	_, err = pgx.ForEachRow(rows, []any{&channel, &count}, func() error {
		depth[channel] = count
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read queue depth: %w", err)
	}
	return depth, nil
}
