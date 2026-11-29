package ratelimit

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	advisoryNamespace int32 = 4101
	reservationWindow       = domain.AttemptTimeout + refillInterval
	cleanupTimeout          = time.Second
)

// ErrAttemptDeadline means the caller must start its HTTP attempt deadline
// before reserving a token and use the same deadline when sending.
var ErrAttemptDeadline = errors.New("rate admission requires an attempt deadline within three seconds")

// Postgres coordinates rate limits with other workers through PostgreSQL.
type Postgres struct {
	pool  *pgxpool.Pool
	lanes map[domain.Channel]lane
}

type lane struct {
	key    int32
	active chan struct{}
}

// NewPostgres uses the supplied pool for dedicated advisory-lock sessions.
// The pool should have at least one connection available per delivery channel.
func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool, lanes: map[domain.Channel]lane{
		domain.ChannelSMS:   {key: 1, active: make(chan struct{}, 1)},
		domain.ChannelEmail: {key: 2, active: make(chan struct{}, 1)},
		domain.ChannelPush:  {key: 3, active: make(chan struct{}, 1)},
	}}
}

// Permit owns one admission and its channel lock until FinishWrite.
type Permit struct {
	conn    *pgxpool.Conn
	lane    lane
	channel domain.Channel
	once    sync.Once
	err     error
}

// Acquire waits for a channel token and persists the failover blackout before
// returning. The caller must call FinishWrite on every path after admission.
func (p *Postgres) Acquire(ctx context.Context, channel domain.Channel) (*Permit, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	deadline, ok := ctx.Deadline()
	if !ok || time.Until(deadline) > domain.AttemptTimeout {
		return nil, ErrAttemptDeadline
	}
	permit, _, err := p.acquire(ctx, channel, func() time.Time { return deadline })
	return permit, err
}

// AcquireAttempt waits under the admission context and returns the HTTP
// deadline started just before the successful reservation. Use that deadline
// for the attempt so the durable blackout covers any eventual write.
func (p *Postgres) AcquireAttempt(ctx context.Context, channel domain.Channel) (*Permit, time.Time, error) {
	return p.acquire(ctx, channel, func() time.Time { return time.Now().Add(domain.AttemptTimeout) })
}

func (p *Postgres) acquire(ctx context.Context, channel domain.Channel, startDeadline func() time.Time) (*Permit, time.Time, error) {
	slot, ok := p.lanes[channel]
	if !ok {
		return nil, time.Time{}, fmt.Errorf("unsupported rate limit channel %q", channel)
	}

	// Let only one local waiter per channel use a database session.
	select {
	case slot.active <- struct{}{}:
	case <-ctx.Done():
		return nil, time.Time{}, ctx.Err()
	}

	conn, err := p.pool.Acquire(ctx)
	if err != nil {
		<-slot.active
		return nil, time.Time{}, fmt.Errorf("open rate limit session: %w", err)
	}
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1, $2)", advisoryNamespace, slot.key); err != nil {
		// The server might have acquired the lock just before cancellation.
		closeErr := discardSession(conn)
		<-slot.active
		return nil, time.Time{}, fmt.Errorf("lock rate limit channel: %w", errors.Join(err, closeErr))
	}

	permit := &Permit{conn: conn, lane: slot, channel: channel}
	var deadline time.Time
	err = waitForToken(ctx, func(ctx context.Context) (time.Duration, error) {
		deadline = startDeadline()
		probe, cancel := context.WithDeadline(ctx, deadline)
		defer cancel()
		return permit.reserve(probe)
	})
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("reserve rate permit: %w", errors.Join(err, permit.unlock()))
	}
	return permit, deadline, nil
}

func (p *Permit) reserve(ctx context.Context) (time.Duration, error) {
	const query = `
		WITH instant AS (
			SELECT clock_timestamp() AS now
		), reserved AS (
			UPDATE channel_rate_limits
			SET next_at = instant.now + $2::bigint * interval '1 microsecond'
			FROM instant
			WHERE channel = $1 AND next_at <= instant.now
			RETURNING 1
		)
		SELECT CASE WHEN EXISTS (SELECT 1 FROM reserved) THEN 0
			ELSE ceil(EXTRACT(EPOCH FROM (next_at - instant.now)) * 1000000)::bigint
			END
		FROM channel_rate_limits CROSS JOIN instant
		WHERE channel = $1`
	var waitMicros int64
	err := p.conn.QueryRow(ctx, query, p.channel, reservationWindow.Microseconds()).Scan(&waitMicros)
	return time.Duration(min(waitMicros, reservationWindow.Microseconds())) * time.Microsecond, err
}

// FinishWrite moves the next admission to DB now plus one refill interval
// after a confirmed write and releases the session lock in all cases.
func (p *Permit) FinishWrite(ctx context.Context, writeErr error) error {
	p.once.Do(func() {
		var updateErr error
		if writeErr == nil {
			ctx, cancel := context.WithTimeout(ctx, cleanupTimeout)
			defer cancel()
			const query = `
				UPDATE channel_rate_limits
				SET next_at = clock_timestamp() + $2::bigint * interval '1 microsecond'
				WHERE channel = $1`
			if _, err := p.conn.Exec(ctx, query, p.channel, refillInterval.Microseconds()); err != nil {
				updateErr = fmt.Errorf("persist rate limit write handoff: %w", err)
			}
		}
		p.err = errors.Join(updateErr, p.unlock())
	})
	return p.err
}

func (p *Permit) unlock() error {
	defer func() { <-p.lane.active }()
	ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
	defer cancel()
	var unlocked bool
	err := p.conn.QueryRow(ctx, "SELECT pg_advisory_unlock($1, $2)", advisoryNamespace, p.lane.key).Scan(&unlocked)
	if err != nil {
		return fmt.Errorf("unlock rate limit channel: %w", errors.Join(err, discardSession(p.conn)))
	}
	if !unlocked {
		return errors.Join(errors.New("rate limit session did not own the advisory lock"), discardSession(p.conn))
	}
	p.conn.Release()
	return nil
}

func discardSession(conn *pgxpool.Conn) error {
	ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
	defer cancel()
	return conn.Hijack().Close(ctx)
}
