package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/observability"
	"github.com/BerkinZorba/Insider/internal/queue"
	"github.com/BerkinZorba/Insider/internal/ratelimit"
	"github.com/BerkinZorba/Insider/internal/repository"
	"github.com/BerkinZorba/Insider/internal/testsupport"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestHealthReflectsDatabaseAndMigrationState(t *testing.T) {
	dsn := testsupport.StartPostgres(t).NewDatabase(t)
	repo, err := repository.Open(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	handler := NewHandler(Dependencies{Repository: repo})

	check := func(status int, state string) {
		t.Helper()
		w := serve(handler, httptest.NewRequest(http.MethodGet, "/health", nil))
		var body struct {
			Status string `json:"status"`
		}
		err := json.Unmarshal(w.Body.Bytes(), &body)
		if w.Code != status || w.Header().Get("Content-Type") != "application/json" || err != nil || body.Status != state {
			t.Fatalf("health = %d %s %v, want %d %q", w.Code, w.Body, w.Header(), status, state)
		}
	}
	check(http.StatusServiceUnavailable, "unavailable")
	migrateNotificationTestDatabase(t, dsn)
	check(http.StatusOK, "ok")

	conn, err := pgx.Connect(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := conn.Close(t.Context()); err != nil {
			t.Errorf("close PostgreSQL test connection: %v", err)
		}
	}()
	if _, err := conn.Exec(t.Context(), "UPDATE schema_migrations SET dirty = true"); err != nil {
		t.Fatal(err)
	}
	check(http.StatusServiceUnavailable, "unavailable")
	if _, err := conn.Exec(t.Context(), "UPDATE schema_migrations SET dirty = false, version = 0"); err != nil {
		t.Fatal(err)
	}
	check(http.StatusServiceUnavailable, "unavailable")
	repo.Close()
	check(http.StatusServiceUnavailable, "unavailable")
}

func TestMetricsAPIScrapesEligibleQueue(t *testing.T) {
	repo, dsn := openNotificationTestDatabase(t)
	handler := NewHandler(Dependencies{Repository: repo})
	email := domain.CreateInput{Recipient: "reader@example.com", Channel: domain.ChannelEmail, Priority: domain.PriorityNormal, Content: "email"}
	push := domain.CreateInput{Recipient: "token", Channel: domain.ChannelPush, Priority: domain.PriorityNormal, Content: "push"}
	inputs := []domain.CreateInput{testSMS("pending"), testSMS("queued"), testSMS("cancelled"), email, email, push}
	batch, err := repo.CreateBatch(t.Context(), inputs, "", "trace")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Cancel(t.Context(), batch.NotificationIDs[2]); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Claim(t.Context(), domain.ChannelPush); err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := conn.Close(t.Context()); err != nil {
			t.Errorf("close PostgreSQL test connection: %v", err)
		}
	}()
	if _, err := conn.Exec(t.Context(), "UPDATE notifications SET status = 'queued' WHERE id = $1", batch.NotificationIDs[1]); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(t.Context(), "UPDATE notifications SET status = 'retrying' WHERE id = $1", batch.NotificationIDs[3]); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(t.Context(), "UPDATE notifications SET status = 'retrying', available_at = now() + interval '1 hour' WHERE id = $1", batch.NotificationIDs[4]); err != nil {
		t.Fatal(err)
	}

	scrape := scrapeMetrics(t, handler)
	assertMetricLine(t, scrape, `notifications_queue_depth{channel="sms"} 2`)
	assertMetricLine(t, scrape, `notifications_queue_depth{channel="email"} 1`)
	assertMetricLine(t, scrape, `notifications_queue_depth{channel="push"} 0`)
	assertMetricLine(t, scrape, "notifications_queue_depth_up 1")
	if strings.Contains(scrape, "notifications_delivery_attempts") {
		t.Fatalf("API scrape contains worker metrics: %s", scrape)
	}

	repo.Close()
	scrape = scrapeMetrics(t, handler)
	assertMetricLine(t, scrape, "notifications_queue_depth_up 0")
	if strings.Contains(scrape, "notifications_queue_depth{") {
		t.Fatalf("failed queue read exposed stale depths: %s", scrape)
	}
}

func TestMetricsWorkerAndCorrelation(t *testing.T) {
	repo, dsn := openNotificationTestDatabase(t)
	var logs bytes.Buffer
	logger := observability.NewLogger(&logs)
	handler := NewHandler(Dependencies{Repository: repo, Logger: logger})
	const correlation = "ops-test-trace"
	const privateContent = "private-notification-content"
	const privateKey = "private-idempotency-key"
	const privateRecipient = "+905551234567"
	const privateProvider = "https://provider.invalid/private-hook"
	r := createRequest(singlePath, strings.Replace(validSMS, "hello", privateContent, 1))
	r.Header.Set("X-Correlation-ID", correlation)
	r.Header.Set("Idempotency-Key", privateKey)
	w := serve(handler, r)
	var accepted repository.AcceptedNotification
	if err := json.Unmarshal(w.Body.Bytes(), &accepted); err != nil || w.Code != http.StatusAccepted ||
		w.Header().Get("X-Correlation-ID") != correlation {
		t.Fatalf("create with correlation = %d %s %v", w.Code, w.Body, w.Header())
	}
	created, err := repo.Get(t.Context(), accepted.ID)
	if err != nil || created.CorrelationID != correlation {
		t.Fatalf("stored notification correlation = %q, %v", created.CorrelationID, err)
	}
	r = createRequest(singlePath, validSMS)
	w = serve(handler, r)
	var generated repository.AcceptedNotification
	if err := json.Unmarshal(w.Body.Bytes(), &generated); err != nil || w.Code != http.StatusAccepted {
		t.Fatalf("create without header = %d %s", w.Code, w.Body)
	}
	generatedTrace := w.Header().Get("X-Correlation-ID")
	generatedRecord, err := repo.Get(t.Context(), generated.ID)
	if err != nil || generatedTrace == "" || generatedRecord.CorrelationID != generatedTrace {
		t.Fatalf("generated correlation = %q, stored %q, %v", generatedTrace, generatedRecord.CorrelationID, err)
	}

	push, err := repo.Create(t.Context(), domain.CreateInput{
		Recipient: "opaque-token", Channel: domain.ChannelPush, Priority: domain.PriorityNormal, Content: "uncertain",
	}, "", "push-trace")
	if err != nil {
		t.Fatal(err)
	}
	email, err := repo.Create(t.Context(), domain.CreateInput{
		Recipient: "reader@example.com", Channel: domain.ChannelEmail, Priority: domain.PriorityNormal, Content: "expire the lease",
	}, "", "fenced-trace")
	if err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	senderErrors := make(chan error, 1)
	sender := metricsSender(func(ctx context.Context, n domain.Notification, written func(error)) domain.AttemptResult {
		switch n.Channel {
		case domain.ChannelPush:
			written(errors.New("write interrupted at " + privateProvider))
			return domain.AttemptResult{Outcome: domain.OutcomeUnknown, ErrorCode: "write_unconfirmed"}
		case domain.ChannelEmail:
			written(nil)
			_, err := pool.Exec(ctx, "UPDATE notifications SET lease_expires_at = clock_timestamp() - interval '1 second' WHERE id = $1", n.ID)
			senderErrors <- err
			// This accepted response cannot win the expired attempt fence.
			return domain.AttemptResult{Outcome: domain.OutcomeAccepted, ProviderMessageID: privateProvider, HTTPStatus: 202}
		default:
			written(nil)
			return domain.AttemptResult{Outcome: domain.OutcomeAccepted, ProviderMessageID: privateProvider, HTTPStatus: 202}
		}
	})
	worker := queue.NewWorker(repo, ratelimit.NewPostgres(pool), sender, logger)

	intake, stop := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- worker.Run(intake) }()
	t.Cleanup(func() {
		stop()
		if err, open := <-done; open && err != nil {
			t.Errorf("worker shutdown: %v", err)
		}
	})

	waitForOpsStatus(t, repo, accepted.ID, domain.StatusDelivered)
	waitForOpsStatus(t, repo, generated.ID, domain.StatusDelivered)
	waitForOpsStatus(t, repo, push.ID, domain.StatusFailed)
	waitForOpsStatus(t, repo, email.ID, domain.StatusFailed)
	if err := <-senderErrors; err != nil {
		t.Fatalf("expire a worker claim: %v", err)
	}
	stop()
	err = <-done
	close(done)
	if err != nil {
		t.Fatal(err)
	}

	scrape := scrapeMetrics(t, worker.MetricsHandler())
	assertMetricLine(t, scrape, `notifications_delivery_attempts_total{channel="sms",outcome="accepted"} 2`)
	assertMetricLine(t, scrape, `notifications_delivery_attempts_total{channel="push",outcome="unknown"} 1`)
	assertMetricLine(t, scrape, `notifications_delivery_attempts_total{channel="email",outcome="accepted"} 0`)
	assertMetricLine(t, scrape, `notifications_delivery_duration_seconds_count{channel="sms"} 2`)
	assertMetricLine(t, scrape, `notifications_delivery_duration_seconds_count{channel="push"} 1`)
	assertMetricLine(t, scrape, `notifications_delivery_duration_seconds_count{channel="email"} 0`)
	assertMetricLine(t, scrape, "# TYPE notifications_delivery_duration_seconds histogram")
	if strings.Contains(scrape, "notifications_queue_depth") {
		t.Fatalf("worker scrape contains API metrics: %s", scrape)
	}

	var apiLog, workerLog bool
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("invalid JSON log line: %v", err)
		}
		if entry["correlation_id"] == correlation && entry["notification_id"] == accepted.ID &&
			entry["channel"] == "sms" && entry["outcome"] == "accepted" {
			apiLog = apiLog || entry["msg"] == "notification accepted"
			workerLog = workerLog || entry["msg"] == "delivery attempt finished"
		}
	}
	if !apiLog || !workerLog {
		t.Fatalf("correlation missing from API or worker logs: %s", &logs)
	}
	for _, private := range []string{privateContent, privateRecipient, privateKey, privateProvider} {
		if strings.Contains(logs.String(), private) || strings.Contains(scrape, private) {
			t.Errorf("telemetry contains private payload %q", private)
		}
	}
}

type metricsSender func(context.Context, domain.Notification, func(error)) domain.AttemptResult

func (f metricsSender) Send(ctx context.Context, n domain.Notification, written func(error)) domain.AttemptResult {
	return f(ctx, n, written)
}

func waitForOpsStatus(t *testing.T, repo *repository.Postgres, id string, status domain.Status) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	ticks := time.NewTicker(20 * time.Millisecond)
	defer ticks.Stop()
	for {
		n, err := repo.Get(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if n.Status == status {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("notification %s = %s, want %s", id, n.Status, status)
		case <-ticks.C:
		}
	}
}

func scrapeMetrics(t *testing.T, handler http.Handler) string {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	r.Header.Set("Accept", "application/openmetrics-text, text/plain")
	w := serve(handler, r)
	media, params, err := mime.ParseMediaType(w.Header().Get("Content-Type"))
	if w.Code != http.StatusOK || err != nil || media != "text/plain" || params["version"] != "0.0.4" {
		t.Fatalf("metrics = %d %v %s", w.Code, w.Header(), w.Body)
	}
	return w.Body.String()
}

func assertMetricLine(t *testing.T, scrape, want string) {
	t.Helper()
	for _, line := range strings.Split(scrape, "\n") {
		if line == want {
			return
		}
	}
	t.Fatalf("metrics missing %s:\n%s", fmt.Sprintf("%q", want), scrape)
}

func (s notificationStoreStub) Ready(context.Context) error { return s.err }

func (s notificationStoreStub) QueueDepth(context.Context) (map[domain.Channel]int64, error) {
	return nil, s.err
}
