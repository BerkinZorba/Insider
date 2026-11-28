package queue_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/queue"
	"github.com/BerkinZorba/Insider/internal/repository"
	"github.com/BerkinZorba/Insider/internal/testsupport"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
)

func TestClaim(t *testing.T) {
	server := testsupport.StartPostgres(t)
	t.Run("due priority FIFO and UUID", func(t *testing.T) {
		repo, db := openQueueTest(t, server)
		// Higher priority comes first, then older availability and smaller UUID.
		seedNotification(t, db, 7, "sms", "high", "pending", "1 day")
		seedNotification(t, db, 6, "email", "high", "pending", "-3 days")
		seedNotification(t, db, 5, "sms", "low", "pending", "-3 days")
		seedNotification(t, db, 4, "sms", "normal", "scheduled", "-3 days")
		seedNotification(t, db, 3, "sms", "high", "queued", "-2 days")
		seedNotification(t, db, 2, "sms", "high", "retrying", "-2 days")
		seedNotification(t, db, 1, "sms", "high", "pending", "-1 day")
		seedNotification(t, db, 8, "sms", "high", "cancelled", "-4 days")
		seedNotification(t, db, 9, "sms", "high", "scheduled", "1 day")

		for _, id := range []int{2, 3, 1, 4, 5} {
			claim, err := repo.Claim(t.Context(), domain.ChannelSMS)
			if err != nil || claim.Notification.ID != queueTestID(id) {
				t.Fatalf("Claim = (%+v, %v), want notification %d", claim, err, id)
			}
			checkLease(t, claim)
		}
		if _, err := repo.Claim(t.Context(), domain.ChannelSMS); !errors.Is(err, repository.ErrNoClaim) {
			t.Fatalf("Claim on an empty SMS lane = %v, want ErrNoClaim", err)
		}
		claim, err := repo.Claim(t.Context(), domain.ChannelEmail)
		if err != nil || claim.Notification.ID != queueTestID(6) {
			t.Fatalf("Claim email = (%+v, %v), want notification 6", claim, err)
		}
	})

	t.Run("skip locked rows", func(t *testing.T) {
		repo, db := openQueueTest(t, server)
		lockedID := seedNotification(t, db, 1, "sms", "high", "pending", "-1 day")
		nextID := seedNotification(t, db, 2, "sms", "normal", "pending", "-1 day")
		tx, err := db.Begin(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
		if _, err := tx.Exec(t.Context(), "SELECT id FROM notifications WHERE id = $1 FOR UPDATE", lockedID); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()
		claim, err := queue.WaitForClaim(ctx, repo, domain.ChannelSMS)
		if err != nil || claim.Notification.ID != nextID {
			t.Fatalf("WaitForClaim with best row locked = (%+v, %v), want %s", claim, err, nextID)
		}
		if err := tx.Commit(t.Context()); err != nil {
			t.Fatal(err)
		}
		claim, err = repo.Claim(t.Context(), domain.ChannelSMS)
		if err != nil || claim.Notification.ID != lockedID {
			t.Fatalf("Claim after unlocking = (%+v, %v), want %s", claim, err, lockedID)
		}
	})

	t.Run("concurrent claims are unique", func(t *testing.T) {
		repo, db := openQueueTest(t, server)
		const jobs = 8
		const workers = 16
		for id := 1; id <= jobs; id++ {
			seedNotification(t, db, id, "sms", "normal", "pending", "-1 day")
		}
		type result struct {
			claim domain.Claim
			err   error
		}
		start := make(chan struct{})
		results := make(chan result, workers)
		for range workers {
			go func() {
				<-start
				claim, err := repo.Claim(t.Context(), domain.ChannelSMS)
				results <- result{claim, err}
			}()
		}
		close(start)
		ids := make(map[string]bool)
		tokens := make(map[string]bool)
		for range workers {
			got := <-results
			if errors.Is(got.err, repository.ErrNoClaim) {
				continue
			}
			if got.err != nil {
				t.Error(got.err)
				continue
			}
			checkLease(t, got.claim)
			id, token := got.claim.Notification.ID, got.claim.Token
			if ids[id] || tokens[token] {
				t.Errorf("duplicate claim for ID %s or token %s", id, token)
			}
			ids[id], tokens[token] = true, true
		}
		if len(ids) != jobs {
			t.Fatalf("claimed %d distinct notifications, want %d", len(ids), jobs)
		}
	})

	t.Run("expired and replaced leases are rejected", func(t *testing.T) {
		repo, db := openQueueTest(t, server)
		id := seedNotification(t, db, 1, "sms", "normal", "pending", "-1 day")
		first, err := repo.Claim(t.Context(), domain.ChannelSMS)
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.ValidateClaim(t.Context(), first); err != nil {
			t.Fatalf("validate current claim: %v", err)
		}
		if _, err := db.Exec(t.Context(),
			"UPDATE notifications SET lease_expires_at = now() - interval '1 second' WHERE id = $1", id); err != nil {
			t.Fatal(err)
		}
		if err := repo.ValidateClaim(t.Context(), first); !errors.Is(err, repository.ErrStaleClaim) {
			t.Fatalf("validate expired claim = %v, want ErrStaleClaim", err)
		}
		if _, err := repo.Claim(t.Context(), domain.ChannelSMS); !errors.Is(err, repository.ErrNoClaim) {
			t.Fatalf("Claim expired processing row = %v, want ErrNoClaim until recovery", err)
		}
		// Emulate the later recovery step to verify fencing after re-claim.
		if _, err := db.Exec(t.Context(),
			"UPDATE notifications SET status = 'queued', lease_token = NULL, lease_expires_at = NULL WHERE id = $1", id); err != nil {
			t.Fatal(err)
		}
		current, err := repo.Claim(t.Context(), domain.ChannelSMS)
		if err != nil || current.Notification.ID != id || current.Token == first.Token {
			t.Fatalf("re-claim = (%+v, %v), want the same notification with a fresh token", current, err)
		}
		if err := repo.ValidateClaim(t.Context(), first); !errors.Is(err, repository.ErrStaleClaim) {
			t.Fatalf("validate replaced claim = %v, want ErrStaleClaim", err)
		}
		if err := repo.ValidateClaim(t.Context(), current); err != nil {
			t.Fatalf("validate replacement claim: %v", err)
		}
	})

	t.Run("idle polling stops on cancellation", func(t *testing.T) {
		repo, _ := openQueueTest(t, server)
		ctx, cancel := context.WithTimeout(t.Context(), 150*time.Millisecond)
		defer cancel()
		if _, err := queue.WaitForClaim(ctx, repo, domain.ChannelPush); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("WaitForClaim on an idle lane = %v, want deadline exceeded", err)
		}
	})
}

func TestCancelRace(t *testing.T) {
	server := testsupport.StartPostgres(t)
	t.Run("pre-claim cancellation is idempotent", func(t *testing.T) {
		repo, db := openQueueTest(t, server)
		for i, status := range []string{"pending", "queued", "retrying", "scheduled"} {
			id := seedNotification(t, db, i+1, "sms", "normal", status, "1 day")
			first, err := repo.Cancel(t.Context(), id)
			if err != nil || first.ID != id || first.Status != domain.StatusCancelled {
				t.Fatalf("Cancel %s = (%+v, %v), want cancelled notification %s", status, first, err, id)
			}
			replay, err := repo.Cancel(t.Context(), id)
			if err != nil || replay.ID != id || replay.Status != domain.StatusCancelled ||
				!replay.UpdatedAt.Equal(first.UpdatedAt) {
				t.Fatalf("repeat Cancel = (%+v, %v), want original cancellation", replay, err)
			}
		}
		if _, err := repo.Cancel(t.Context(), queueTestID(42)); !errors.Is(err, repository.ErrNotFound) {
			t.Fatalf("Cancel missing notification = %v, want ErrNotFound", err)
		}
	})

	t.Run("processing and delivered conflict", func(t *testing.T) {
		repo, db := openQueueTest(t, server)
		id := seedNotification(t, db, 1, "sms", "normal", "pending", "-1 day")
		if _, err := repo.Claim(t.Context(), domain.ChannelSMS); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.Cancel(t.Context(), id); !errors.Is(err, repository.ErrCancelConflict) {
			t.Fatalf("Cancel processing notification = %v, want ErrCancelConflict", err)
		}
		if _, err := db.Exec(t.Context(), `
			UPDATE notifications SET status = 'delivered', lease_token = NULL, lease_expires_at = NULL,
				provider_message_id = 'accepted' WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.Cancel(t.Context(), id); !errors.Is(err, repository.ErrCancelConflict) {
			t.Fatalf("Cancel delivered notification = %v, want ErrCancelConflict", err)
		}
	})

	t.Run("simultaneous claim and cancel have exactly one winner", func(t *testing.T) {
		repo, db := openQueueTest(t, server)
		for i := 1; i <= 20; i++ {
			id := seedNotification(t, db, i, "sms", "high", "pending", "-1 day")
			start := make(chan struct{})
			cancelled := make(chan error, 1)
			claimed := make(chan error, 1)
			go func() {
				<-start
				_, err := repo.Cancel(t.Context(), id)
				cancelled <- err
			}()
			go func() {
				<-start
				_, err := repo.Claim(t.Context(), domain.ChannelSMS)
				claimed <- err
			}()
			close(start)
			cancelErr, claimErr := <-cancelled, <-claimed
			var want domain.Status
			switch {
			case cancelErr == nil && errors.Is(claimErr, repository.ErrNoClaim):
				want = domain.StatusCancelled
			case claimErr == nil && errors.Is(cancelErr, repository.ErrCancelConflict):
				want = domain.StatusProcessing
			default:
				t.Fatalf("notification %s: Cancel = %v, Claim = %v", id, cancelErr, claimErr)
			}
			n, err := repo.Get(t.Context(), id)
			if err != nil || n.Status != want {
				t.Fatalf("Get = (%+v, %v), want persisted status %s", n, err, want)
			}
		}
	})
}

func checkLease(t *testing.T, claim domain.Claim) {
	t.Helper()
	n := claim.Notification
	if n.Status != domain.StatusProcessing || n.AttemptCount != 0 ||
		claim.Token == "" || n.LeaseToken == nil || claim.Token != *n.LeaseToken ||
		n.LeaseExpiresAt == nil || !claim.ExpiresAt.Equal(*n.LeaseExpiresAt) ||
		claim.ExpiresAt.Sub(n.UpdatedAt) != 15*time.Second {
		t.Fatalf("unexpected processing lease: %+v", claim)
	}
}

func openQueueTest(t *testing.T, server *testsupport.Postgres) (*repository.Postgres, *pgx.Conn) {
	t.Helper()
	dsn := server.NewDatabase(t)
	migrationDir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	source := url.URL{Scheme: "file", Path: migrationDir}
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
	repo, err := repository.Open(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	db, err := pgx.Connect(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return repo, db
}

func seedNotification(t *testing.T, db *pgx.Conn, i int, channel, priority, status, availability string) string {
	t.Helper()
	id := queueTestID(i)
	// Use a fixed past instant for exact ties, and the DB clock for future rows.
	if _, err := db.Exec(t.Context(), `
		INSERT INTO notifications (id, recipient, channel, content, priority, status, correlation_id, available_at, scheduled_at)
		SELECT $1::uuid, 'recipient', $2::notification_channel, 'message', $3::notification_priority,
			$4::notification_status, 'queue-test', due,
			CASE WHEN $4 = 'scheduled' THEN due END
		FROM (SELECT CASE WHEN $5::interval > interval '0' THEN now()
			ELSE '2020-01-01 UTC'::timestamptz END + $5::interval AS due) AS fixture`,
		id, channel, priority, status, availability); err != nil {
		t.Fatal(err)
	}
	return id
}

func queueTestID(i int) string {
	return fmt.Sprintf("00000000-0000-0000-0000-%012d", i)
}
