package repository

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/BerkinZorba/Insider/internal/observability"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/attribute"
)

// ErrIdempotencyConflict means the key belongs to a different request in the same operation.
var ErrIdempotencyConflict = errors.New("idempotency key was used with different input")

type createOperation string

const (
	singleOperation createOperation = "single"
	batchOperation  createOperation = "batch"
)

// createAtomically returns a result only after the resource and any snapshot
// have committed together. A replay bypasses creation and reads the snapshot.
func createAtomically[T any](
	ctx context.Context,
	pool *pgxpool.Pool,
	operation createOperation,
	key string,
	hash [sha256.Size]byte,
	create func(context.Context, pgx.Tx) (T, string, error),
) (result T, resultErr error) {
	ctx, span := observability.StartDBSpan(ctx, "postgres.enqueue")
	defer func() { observability.EndDBSpan(span, resultErr) }()
	span.SetAttributes(attribute.String("notification.enqueue.operation", string(operation)))
	err := pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		if key != "" {
			replayed, err := reserveOrReplay(ctx, tx, operation, key, hash, &result)
			if err != nil || replayed {
				return err
			}
		}

		accepted, id, err := create(ctx, tx)
		if err != nil {
			return err
		}
		if key != "" {
			if err := finalizeReservation(ctx, tx, operation, key, id, accepted); err != nil {
				return err
			}
		}
		idKey := "notification.id"
		if operation == batchOperation {
			idKey = "notification.batch.id"
		}
		span.SetAttributes(attribute.String(idKey, id))
		result = accepted
		return nil
	})
	if err != nil {
		var zero T
		return zero, fmt.Errorf("create %s: %w", operation, err)
	}
	return result, nil
}

func reserveOrReplay(
	ctx context.Context, tx pgx.Tx, operation createOperation, key string, hash [sha256.Size]byte, result any,
) (bool, error) {
	reservation, err := tx.Exec(ctx, `
		INSERT INTO idempotency_keys (operation, key, request_hash) VALUES ($1, $2, $3)
		ON CONFLICT (operation, key) DO NOTHING`, operation, key, hash[:])
	if err != nil {
		return false, fmt.Errorf("reserve idempotency key: %w", err)
	}
	if reservation.RowsAffected() == 1 {
		return false, nil
	}

	// ON CONFLICT may have waited for a concurrent transaction whose row
	// was invisible to the INSERT's snapshot. READ COMMITTED refreshes it here.
	var storedHash, body []byte
	err = tx.QueryRow(ctx, `
		SELECT request_hash, response_body FROM idempotency_keys
		WHERE operation = $1 AND key = $2`, operation, key).Scan(&storedHash, &body)
	if err != nil {
		return false, fmt.Errorf("read idempotency snapshot: %w", err)
	}
	if !bytes.Equal(storedHash, hash[:]) {
		return false, ErrIdempotencyConflict
	}
	if err := json.Unmarshal(body, result); err != nil {
		return false, fmt.Errorf("decode idempotency snapshot: %w", err)
	}
	return true, nil
}

func finalizeReservation(ctx context.Context, tx pgx.Tx, operation createOperation, key, id string, result any) error {
	saved, err := tx.Exec(ctx, `
		UPDATE idempotency_keys
		SET response_body = $3,
			notification_id = CASE WHEN operation IN ('single', 'dlq_replay') THEN $4::uuid END,
			batch_id = CASE WHEN operation = 'batch' THEN $4::uuid END
		WHERE operation = $1 AND key = $2 AND response_body IS NULL`, operation, key, result, id)
	if err != nil {
		return fmt.Errorf("save idempotency snapshot: %w", err)
	}
	if saved.RowsAffected() != 1 {
		return errors.New("idempotency reservation was not finalized")
	}
	return nil
}
