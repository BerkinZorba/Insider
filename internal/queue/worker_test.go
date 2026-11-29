package queue_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BerkinZorba/Insider/internal/delivery"
	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/queue"
	"github.com/BerkinZorba/Insider/internal/ratelimit"
	"github.com/BerkinZorba/Insider/internal/repository"
	"github.com/BerkinZorba/Insider/internal/testsupport"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestScheduledWorker(t *testing.T) {
	repo, db := openQueueTest(t, testsupport.StartPostgres(t))
	type dispatch struct {
		id string
		at time.Time
	}
	sends := make(chan dispatch, 2)
	sender := sendFunc(func(ctx context.Context, n domain.Notification, handoff func(error)) delivery.Result {
		at, err := repo.DatabaseTime(ctx)
		if err != nil {
			t.Errorf("read dispatch time: %v", err)
		}
		sends <- dispatch{id: n.ID, at: at}
		handoff(nil)
		return delivery.Result{Outcome: delivery.OutcomeAccepted, ProviderMessageID: "scheduled-receipt", HTTPStatus: http.StatusAccepted}
	})
	startTestWorker(t, repo, db.Config().ConnString(), sender)
	now, err := repo.DatabaseTime(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	// Retain sub-microsecond precision to detect an availability timestamp rounded down.
	due := now.Add(time.Second + time.Nanosecond)
	input := domain.CreateInput{Recipient: "+12025550123", Channel: domain.ChannelSMS, Content: "scheduled", Priority: domain.PriorityNormal, ScheduledAt: &due}
	accepted, err := repo.Create(t.Context(), input, "scheduled-key", "scheduled-test")
	if err != nil || accepted.Status != domain.StatusScheduled {
		t.Fatalf("create scheduled work = %+v, %v", accepted, err)
	}
	if n := getNotification(t, repo, accepted.ID); n.ScheduledAt == nil || !n.AvailableAt.Equal(*n.ScheduledAt) || n.AvailableAt.Before(due) {
		t.Fatalf("persisted schedule was earlier than requested %v: %+v", due, n)
	}
	later := due.Add(time.Hour)
	input.ScheduledAt = &later
	candidate, err := repo.Create(t.Context(), input, "", "cancel-scheduled")
	if err != nil {
		t.Fatal(err)
	}
	if cancelled, err := repo.Cancel(t.Context(), candidate.ID); err != nil || cancelled.Status != domain.StatusCancelled || cancelled.AttemptCount != 0 {
		t.Fatalf("cancel waiting work = %+v, %v", cancelled, err)
	}
	waitForNotification(t, repo, accepted.ID, domain.StatusDelivered, 1)
	select {
	case send := <-sends:
		if send.id != accepted.ID || send.at.Before(due) {
			t.Fatalf("dispatch = %+v, want %s at or after %v", send, accepted.ID, due)
		}
	default:
		t.Fatal("delivery had no dispatch")
	}
	if n := getNotification(t, repo, candidate.ID); n.Status != domain.StatusCancelled || n.AttemptCount != 0 {
		t.Fatalf("cancelled notification changed: %+v", n)
	}
	input.ScheduledAt = &due
	if replay, err := repo.Create(t.Context(), input, "scheduled-key", "replayed-after-due"); err != nil || replay != accepted {
		t.Fatalf("replay after due = %+v, %v, want %+v", replay, err, accepted)
	}
}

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

func openQueueTest(t testing.TB, server *testsupport.Postgres) (*repository.Postgres, *pgx.Conn) {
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

func TestAttemptFencingAndRecovery(t *testing.T) {
	repo, db := openQueueTest(t, testsupport.StartPostgres(t))
	ctx := t.Context()
	beforeID := seedNotification(t, db, 1, "sms", "normal", "pending", "-1 day")
	before := claimForTest(t, repo)
	if _, err := db.Exec(ctx, "UPDATE notifications SET lease_expires_at = clock_timestamp() + interval '3 seconds' WHERE id = $1", beforeID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.BeginAttempt(ctx, before); !errors.Is(err, repository.ErrStaleClaim) {
		t.Fatalf("begin with insufficient lease time = %v, want stale claim", err)
	}
	if n := getNotification(t, repo, beforeID); n.AttemptCount != 0 {
		t.Fatalf("insufficient lease used an attempt: %+v", n)
	}
	expireClaim(t, db, beforeID)

	afterID := seedNotification(t, db, 2, "sms", "normal", "pending", "-1 day")
	after := claimForTest(t, repo)
	type startResult struct {
		attempt domain.Attempt
		err     error
	}
	starts := make(chan startResult, 2)
	for range 2 {
		go func() {
			a, err := repo.BeginAttempt(ctx, after)
			starts <- startResult{a, err}
		}()
	}
	var a domain.Attempt
	wins := 0
	for range 2 {
		got := <-starts
		if got.err == nil {
			wins++
			a = got.attempt
		} else if !errors.Is(got.err, repository.ErrStaleClaim) {
			t.Fatal(got.err)
		}
	}
	if wins != 1 || a.NotificationID != afterID || a.Number != 1 || a.LeaseToken != after.Token || a.StartedAt.IsZero() {
		t.Fatalf("competing begins: winners=%d, attempt=%+v", wins, a)
	}
	if err := repo.ReleaseClaim(ctx, after); !errors.Is(err, repository.ErrStaleClaim) {
		t.Fatalf("release with a recorded attempt = %v, want stale claim", err)
	}
	expireClaim(t, db, afterID)
	accepted := domain.AttemptResult{Outcome: domain.OutcomeAccepted, ProviderMessageID: "accepted", HTTPStatus: 202}
	if err := repo.FinishAttempt(ctx, after, a, accepted, time.Time{}); !errors.Is(err, repository.ErrStaleClaim) {
		t.Fatalf("finish expired attempt = %v, want stale claim", err)
	}

	if count, err := repo.SweepExpired(ctx, 1); err != nil || count != 1 {
		t.Fatalf("sweep limited to one = (%d, %v)", count, err)
	}
	if n := getNotification(t, repo, beforeID); n.Status != domain.StatusQueued || n.AttemptCount != 0 ||
		n.LeaseToken != nil || n.LeaseExpiresAt != nil || n.DeadLetteredAt != nil {
		t.Fatalf("expired before begin should be requeued: %+v", n)
	}
	if count, err := repo.SweepExpired(ctx, 5); err != nil || count != 1 {
		t.Fatalf("sweep remaining = (%d, %v)", count, err)
	}
	if n := getNotification(t, repo, afterID); n.Status != domain.StatusFailed || n.AttemptCount != 1 ||
		n.LeaseToken != nil || n.LeaseExpiresAt != nil || n.DeadLetteredAt == nil ||
		n.FailureReason == nil || *n.FailureReason != "delivery_unknown" {
		t.Fatalf("expired after begin should be quarantined: %+v", n)
	}
	var outcome domain.AttemptOutcome
	var errorCode string
	var finish time.Time
	if err := db.QueryRow(ctx, "SELECT outcome, error_code, finished_at FROM delivery_attempts WHERE notification_id = $1", afterID).
		Scan(&outcome, &errorCode, &finish); err != nil || outcome != domain.OutcomeUnknown || errorCode != "delivery_unknown" || finish.IsZero() {
		t.Fatalf("swept attempt = (%s, %s, %v, %v)", outcome, errorCode, finish, err)
	}
	if count, err := repo.SweepExpired(ctx, 5); err != nil || count != 0 {
		t.Fatalf("repeat sweep = (%d, %v)", count, err)
	}

	replacement := claimForTest(t, repo)
	if replacement.Notification.ID != beforeID || replacement.Token == before.Token {
		t.Fatalf("reclaimed notification = %+v, want fresh token for %s", replacement, beforeID)
	}
	if _, err := repo.BeginAttempt(ctx, before); !errors.Is(err, repository.ErrStaleClaim) {
		t.Fatalf("begin with replaced token = %v, want stale claim", err)
	}
	a, err := repo.BeginAttempt(ctx, replacement)
	if err != nil || a.Number != 1 {
		t.Fatalf("begin replacement = (%+v, %v)", a, err)
	}
	invalid := accepted
	invalid.HTTPStatus = 700
	if err := repo.FinishAttempt(ctx, replacement, a, invalid, time.Time{}); err == nil {
		t.Fatal("invalid attempt audit unexpectedly committed")
	}
	if n := getNotification(t, repo, beforeID); n.Status != domain.StatusProcessing || n.ProviderMessageID != nil {
		t.Fatalf("notification update survived failed audit write: %+v", n)
	}
	if err := repo.FinishAttempt(ctx, replacement, a, accepted, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if err := repo.FinishAttempt(ctx, replacement, a, accepted, time.Time{}); !errors.Is(err, repository.ErrStaleClaim) {
		t.Fatalf("repeat finish = %v, want stale claim", err)
	}
	if n := getNotification(t, repo, beforeID); n.Status != domain.StatusDelivered || n.ProviderMessageID == nil ||
		*n.ProviderMessageID != "accepted" || n.LeaseToken != nil {
		t.Fatalf("invalid delivered notification: %+v", n)
	}
	if _, err := repo.Claim(ctx, domain.ChannelSMS); !errors.Is(err, repository.ErrNoClaim) {
		t.Fatalf("claim after recovery = %v, want empty lane", err)
	}
}

func TestWorkerRetryExhaustion(t *testing.T) {
	repo, db := openQueueTest(t, testsupport.StartPostgres(t))
	id := seedNotification(t, db, 1, "sms", "normal", "pending", "-1 day")
	var calls atomic.Int32
	var active atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if active.Add(1) != 1 {
			t.Error("attempts for one notification overlapped")
		}
		defer active.Add(-1)
		_, _ = io.Copy(io.Discard, r.Body)
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)
	webhook := webhookForTest(t, server.URL)
	startTestWorker(t, repo, db.Config().ConnString(), webhook)
	startTestWorker(t, repo, db.Config().ConnString(), webhook)

	for i := int16(1); i <= 5; i++ {
		want := domain.StatusRetrying
		if i == 5 {
			want = domain.StatusFailed
		}
		n := waitForNotification(t, repo, id, want, i)
		if i == 5 {
			if n.DeadLetteredAt == nil || n.FailureReason == nil || *n.FailureReason != "attempts_exhausted" ||
				n.LeaseToken != nil || n.LeaseExpiresAt != nil {
				t.Fatalf("exhausted notification = %+v", n)
			}
			continue
		}
		if i == 1 && n.AvailableAt.Sub(n.UpdatedAt) < 29*time.Second {
			t.Fatalf("Retry-After was ignored: %+v", n)
		}
		// Advance the retry eligibility in the fixture after checking persistence.
		if _, err := db.Exec(t.Context(), "UPDATE notifications SET available_at = clock_timestamp() WHERE id = $1", id); err != nil {
			t.Fatal(err)
		}
	}

	var count, completed, leases int
	if err := db.QueryRow(t.Context(), `
		SELECT count(*), count(*) FILTER (WHERE finished_at IS NOT NULL AND outcome = 'transient'), count(DISTINCT lease_token)
		FROM delivery_attempts WHERE notification_id = $1`, id).Scan(&count, &completed, &leases); err != nil {
		t.Fatal(err)
	}
	if count != 5 || completed != 5 || leases != 5 || calls.Load() != 5 {
		t.Fatalf("attempts=%d, completed=%d, leases=%d, provider calls=%d, want five of each", count, completed, leases, calls.Load())
	}
	if _, err := repo.Claim(t.Context(), domain.ChannelSMS); !errors.Is(err, repository.ErrNoClaim) {
		t.Fatalf("claim after exhaustion = %v, want empty lane", err)
	}
}

func TestWorkerTerminalFailures(t *testing.T) {
	repo, db := openQueueTest(t, testsupport.StartPostgres(t))
	for i, test := range []struct {
		name, reason string
		status       int
		outcome      domain.AttemptOutcome
	}{
		{"provider rejection", "provider_rejected", 400, domain.OutcomePermanent},
		{"ambiguous acceptance", "delivery_unknown", 202, domain.OutcomeUnknown},
	} {
		t.Run(test.name, func(t *testing.T) {
			id := seedNotification(t, db, i+1, "sms", "normal", "pending", "-1 day")
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				w.WriteHeader(test.status)
			}))
			t.Cleanup(server.Close)
			startTestWorker(t, repo, db.Config().ConnString(), webhookForTest(t, server.URL))
			n := waitForNotification(t, repo, id, domain.StatusFailed, 1)
			if n.DeadLetteredAt == nil || n.FailureReason == nil || *n.FailureReason != test.reason {
				t.Fatalf("failed notification = %+v, want reason %q", n, test.reason)
			}
			var got domain.AttemptOutcome
			var status int
			if err := db.QueryRow(t.Context(), "SELECT outcome, http_status FROM delivery_attempts WHERE notification_id = $1", id).
				Scan(&got, &status); err != nil || got != test.outcome || status != test.status {
				t.Fatalf("attempt result = (%s, %d, %v), want (%s, %d)", got, status, err, test.outcome, test.status)
			}
		})
	}
}

func TestWorkerRetainsRequestBudgetAfterAdmission(t *testing.T) {
	repo, db := openQueueTest(t, testsupport.StartPostgres(t))
	if _, err := db.Exec(t.Context(), "SELECT pg_advisory_lock(4101, 1)"); err != nil {
		t.Fatal(err)
	}
	id := seedNotification(t, db, 1, "sms", "normal", "pending", "-1 day")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		writeAcceptance(w)
	}))
	t.Cleanup(server.Close)
	webhook := webhookForTest(t, server.URL)
	sender := sendFunc(func(ctx context.Context, n domain.Notification, handoff func(error)) delivery.Result {
		deadline, _ := ctx.Deadline()
		if remaining := time.Until(deadline); remaining <= 2*time.Second || remaining > 3*time.Second {
			t.Errorf("provider request budget = %v, want approximately three seconds after admission", remaining)
		}
		return webhook.Send(ctx, n, handoff)
	})
	startTestWorker(t, repo, db.Config().ConnString(), sender)
	waitForBurst(t, time.Second, func(ctx context.Context) (bool, error) {
		var waiting bool
		err := db.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM pg_locks
				WHERE locktype = 'advisory' AND classid = 4101 AND objid = 1 AND NOT granted)`).Scan(&waiting)
		return waiting, err
	})
	time.Sleep(1250 * time.Millisecond)
	if _, err := db.Exec(t.Context(), "SELECT pg_advisory_unlock(4101, 1)"); err != nil {
		t.Fatal(err)
	}
	waitForNotification(t, repo, id, domain.StatusDelivered, 1)
}

type sendFunc func(context.Context, domain.Notification, func(error)) delivery.Result

func (send sendFunc) Send(ctx context.Context, n domain.Notification, handoff func(error)) delivery.Result {
	return send(ctx, n, handoff)
}

func TestWorkerShutdown(t *testing.T) {
	dbServer := testsupport.StartPostgres(t)
	t.Run("drains an in-flight request", func(t *testing.T) {
		repo, db := openQueueTest(t, dbServer)
		id := seedNotification(t, db, 1, "sms", "normal", "pending", "-1 day")
		started := make(chan struct{})
		proceed := make(chan struct{})
		var calls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			if calls.Add(1) == 1 {
				close(started)
				select {
				case <-proceed:
				case <-r.Context().Done():
					return
				}
			}
			writeAcceptance(w)
		}))
		t.Cleanup(server.Close)
		defer closeOnExit(proceed)
		stop, done := startTestWorker(t, repo, db.Config().ConnString(), webhookForTest(t, server.URL))
		select {
		case <-started:
		case <-time.After(4 * time.Second):
			t.Fatal("provider never received the in-flight request")
		}
		stop()
		next := seedNotification(t, db, 2, "sms", "normal", "pending", "-1 day")
		close(proceed)
		waitForWorker(t, done)
		if n := getNotification(t, repo, id); n.Status != domain.StatusDelivered || n.AttemptCount != 1 {
			t.Fatalf("in-flight attempt did not drain: %+v", n)
		}
		if n := getNotification(t, repo, next); n.Status != domain.StatusPending || n.AttemptCount != 0 || calls.Load() != 1 {
			t.Fatalf("started work after shutdown: notification=%+v, provider calls=%d", n, calls.Load())
		}
	})

	t.Run("returns a claim waiting for admission", func(t *testing.T) {
		repo, db := openQueueTest(t, dbServer)
		if _, err := db.Exec(t.Context(), "SELECT pg_advisory_lock(4101, 1)"); err != nil {
			t.Fatal(err)
		}
		id := seedNotification(t, db, 1, "sms", "normal", "pending", "-1 day")
		server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Error("sent a request without admission")
		}))
		t.Cleanup(server.Close)
		stop, done := startTestWorker(t, repo, db.Config().ConnString(), webhookForTest(t, server.URL))
		waitForNotification(t, repo, id, domain.StatusProcessing, 0)
		stop()
		waitForWorker(t, done)
		if n := getNotification(t, repo, id); n.Status != domain.StatusQueued || n.LeaseToken != nil || n.AttemptCount != 0 {
			t.Fatalf("unstarted claim was not released: %+v", n)
		}
	})
}

func expireClaim(t *testing.T, db *pgx.Conn, id string) {
	t.Helper()
	if _, err := db.Exec(t.Context(), "UPDATE notifications SET lease_expires_at = clock_timestamp() - interval '1 second' WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
}

func claimForTest(t *testing.T, repo *repository.Postgres) domain.Claim {
	t.Helper()
	claim, err := repo.Claim(t.Context(), domain.ChannelSMS)
	if err != nil {
		t.Fatal(err)
	}
	return claim
}

func getNotification(t *testing.T, repo *repository.Postgres, id string) domain.Notification {
	t.Helper()
	n, err := repo.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func waitForNotification(t *testing.T, repo *repository.Postgres, id string, status domain.Status, attempts int16) domain.Notification {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	for {
		n, err := repo.Get(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if n.Status == status && n.AttemptCount == attempts {
			return n
		}
		select {
		case <-ctx.Done():
			t.Fatalf("last state = %+v, want %s after %d attempt(s)", n, status, attempts)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func webhookForTest(t testing.TB, endpoint string) *delivery.Webhook {
	t.Helper()
	webhook, err := delivery.NewWebhook(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	return webhook
}

func startTestWorker(t testing.TB, repo *repository.Postgres, dsn string, sender queue.Sender) (context.CancelFunc, <-chan struct{}) {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	logger := slog.New(slog.NewTextHandler(t.Output(), &slog.HandlerOptions{Level: slog.LevelWarn}))
	worker := queue.NewWorker(repo, ratelimit.NewPostgres(pool), sender, logger)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := worker.Run(ctx); err != nil {
			t.Errorf("run worker: %v", err)
		}
	}()
	t.Cleanup(func() {
		cancel()
		waitForWorker(t, done)
	})
	return cancel, done
}

func waitForWorker(t testing.TB, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(11 * time.Second):
		t.Error("worker did not shut down")
	}
}

func closeOnExit(ch chan struct{}) {
	select {
	case <-ch:
	default:
		close(ch)
	}
}

func writeAcceptance(w http.ResponseWriter) {
	w.WriteHeader(http.StatusAccepted)
	_, _ = io.WriteString(w, `{"messageId":"accepted","status":"accepted","timestamp":"2026-11-29T11:00:00Z"}`)
}
