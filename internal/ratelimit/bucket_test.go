package ratelimit

import (
	"context"
	"errors"
	"io"
	"net/url"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/testsupport"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestBucketRollingWindowAndIdleCapacity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var next time.Time
		reserve := func(context.Context) (time.Duration, error) {
			if wait := time.Until(next); wait > 0 {
				return wait, nil
			}
			next = time.Now().Add(refillInterval)
			return 0, nil
		}
		start := time.Now()
		for i := 0; i <= 100; i++ {
			if err := waitForToken(t.Context(), reserve); err != nil {
				t.Fatal(err)
			}
			if elapsed, want := time.Since(start), time.Duration(i)*10*time.Millisecond; elapsed != want {
				t.Fatalf("start %d at %v, want %v", i, elapsed, want)
			}
		}

		time.Sleep(time.Hour)
		start = time.Now()
		if err := waitForToken(t.Context(), reserve); err != nil {
			t.Fatal(err)
		}
		if elapsed := time.Since(start); elapsed != 0 {
			t.Fatalf("first after idle waited %v", elapsed)
		}
		if err := waitForToken(t.Context(), reserve); err != nil {
			t.Fatal(err)
		}
		if elapsed := time.Since(start); elapsed != 10*time.Millisecond {
			t.Fatalf("second after idle waited %v, want 10 ms", elapsed)
		}
	})
}

func TestPostgresPermits(t *testing.T) {
	db, one, two := openLimiters(t)
	t.Run("attempt deadline is required", func(t *testing.T) {
		if _, err := one.Acquire(t.Context(), domain.ChannelSMS); !errors.Is(err, ErrAttemptDeadline) {
			t.Fatalf("Acquire without deadline = %v, want ErrAttemptDeadline", err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
		defer cancel()
		if _, err := one.Acquire(ctx, domain.ChannelSMS); !errors.Is(err, ErrAttemptDeadline) {
			t.Fatalf("Acquire with long deadline = %v, want ErrAttemptDeadline", err)
		}
	})

	t.Run("write handoff releases a single lane", func(t *testing.T) {
		before := dbTime(t, db)
		first := acquirePermit(t, one, domain.ChannelSMS)
		after := dbTime(t, db)
		reserved := nextTime(t, db, domain.ChannelSMS)
		if reserved.Before(before.Add(3010*time.Millisecond)) || reserved.After(after.Add(3010*time.Millisecond)) {
			t.Fatalf("reserved next_at = %v, outside the 3.010 second blackout", reserved)
		}
		assertBlocked(t, two, domain.ChannelSMS)
		push := acquirePermit(t, two, domain.ChannelPush)
		if err := push.FinishWrite(t.Context(), nil); err != nil {
			t.Fatal(err)
		}

		before = dbTime(t, db)
		if err := first.FinishWrite(t.Context(), nil); err != nil {
			t.Fatal(err)
		}
		after = dbTime(t, db)
		handoff := nextTime(t, db, domain.ChannelSMS)
		if handoff.Before(before.Add(10*time.Millisecond)) || handoff.After(after.Add(10*time.Millisecond)) {
			t.Fatalf("write handoff next_at = %v, want DB now + 10 ms", handoff)
		}
		if err := first.FinishWrite(t.Context(), nil); err != nil {
			t.Fatalf("repeat FinishWrite: %v", err)
		}
		if unchanged := nextTime(t, db, domain.ChannelSMS); !unchanged.Equal(handoff) {
			t.Fatalf("repeat FinishWrite moved next_at to %v from %v", unchanged, handoff)
		}

		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		second, err := two.Acquire(ctx, domain.ChannelSMS)
		if err != nil {
			t.Fatalf("Acquire after handoff: %v", err)
		}
		defer func() { _ = second.FinishWrite(t.Context(), nil) }()
		if admittedAt := nextTime(t, db, domain.ChannelSMS).Add(-3010 * time.Millisecond); admittedAt.Before(handoff) {
			t.Fatalf("next permit admitted at %v, want at or after %v", admittedAt, handoff)
		}
	})

	t.Run("failed write preserves blackout", func(t *testing.T) {
		permit := acquirePermit(t, one, domain.ChannelEmail)
		reserved := nextTime(t, db, domain.ChannelEmail)
		if err := permit.FinishWrite(t.Context(), io.ErrUnexpectedEOF); err != nil {
			t.Fatal(err)
		}
		assertBlocked(t, two, domain.ChannelEmail)
		if unchanged := nextTime(t, db, domain.ChannelEmail); !unchanged.Equal(reserved) {
			t.Fatalf("failed write moved next_at to %v from %v", unchanged, reserved)
		}
	})

	t.Run("lost session preserves blackout for replacement", func(t *testing.T) {
		permit := acquirePermit(t, one, domain.ChannelSMS)
		reserved := nextTime(t, db, domain.ChannelSMS)
		var pid int32
		if err := db.QueryRow(t.Context(), `
			SELECT pid FROM pg_locks
			WHERE locktype = 'advisory' AND classid = 4101 AND objid = 1 AND granted`).Scan(&pid); err != nil {
			t.Fatal(err)
		}
		var terminated bool
		if err := db.QueryRow(t.Context(), "SELECT pg_terminate_backend($1, 1000)", pid).Scan(&terminated); err != nil || !terminated {
			t.Fatalf("terminate limiter backend %d = (%v, %v)", pid, terminated, err)
		}
		_ = permit.FinishWrite(t.Context(), io.ErrUnexpectedEOF)
		assertBlocked(t, two, domain.ChannelSMS)
		if unchanged := nextTime(t, db, domain.ChannelSMS); !unchanged.Equal(reserved) {
			t.Fatalf("lost session moved next_at to %v from %v", unchanged, reserved)
		}
		replacement := acquirePermit(t, two, domain.ChannelSMS)
		if admittedAt := nextTime(t, db, domain.ChannelSMS).Add(-3010 * time.Millisecond); admittedAt.Before(reserved) {
			t.Fatalf("replacement admitted at %v before blackout ended at %v", admittedAt, reserved)
		}
		if err := replacement.FinishWrite(t.Context(), nil); err != nil {
			t.Fatal(err)
		}
	})
}

func assertBlocked(t *testing.T, limiter *Postgres, channel domain.Channel) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 80*time.Millisecond)
	defer cancel()
	permit, err := limiter.Acquire(ctx, channel)
	if permit != nil {
		_ = permit.FinishWrite(t.Context(), io.ErrUnexpectedEOF)
	}
	if !errors.Is(err, context.DeadlineExceeded) || permit != nil {
		t.Fatalf("Acquire blocked channel %q = (%v, %v), want deadline exceeded", channel, permit, err)
	}
}

func acquirePermit(t *testing.T, limiter *Postgres, channel domain.Channel) *Permit {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	t.Cleanup(cancel)
	permit, err := limiter.Acquire(ctx, channel)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = permit.FinishWrite(context.Background(), io.ErrUnexpectedEOF) })
	return permit
}

func openLimiters(t *testing.T) (*pgxpool.Pool, *Postgres, *Postgres) {
	t.Helper()
	dsn := testsupport.StartPostgres(t).NewDatabase(t)
	dir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	source := url.URL{Scheme: "file", Path: dir}
	m, err := migrate.New(source.String(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sourceErr, dbErr := m.Close(); sourceErr != nil || dbErr != nil {
			t.Error(errors.Join(sourceErr, dbErr))
		}
	})
	if err := m.Up(); err != nil {
		t.Fatal(err)
	}

	pool := func() *pgxpool.Pool {
		p, err := pgxpool.New(t.Context(), dsn)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(p.Close)
		return p
	}
	return pool(), NewPostgres(pool()), NewPostgres(pool())
}

func dbTime(t *testing.T, db *pgxpool.Pool) time.Time {
	t.Helper()
	var now time.Time
	if err := db.QueryRow(t.Context(), "SELECT clock_timestamp()").Scan(&now); err != nil {
		t.Fatal(err)
	}
	return now
}

func nextTime(t *testing.T, db *pgxpool.Pool, channel domain.Channel) time.Time {
	t.Helper()
	var next time.Time
	if err := db.QueryRow(t.Context(), "SELECT next_at FROM channel_rate_limits WHERE channel = $1", channel).Scan(&next); err != nil {
		t.Fatal(err)
	}
	return next
}
