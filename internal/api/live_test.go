package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/repository"
	"github.com/coder/websocket"
)

func liveTestPath(id string) string {
	return singlePath + "/" + id + "/status/ws"
}

func TestLiveStatusValidation(t *testing.T) {
	handler := NewHandler(Dependencies{Repository: notificationStoreStub{t: t}})
	assertAPIError(t, serve(handler, httptest.NewRequest(http.MethodGet, liveTestPath("bad-id"), nil)),
		http.StatusBadRequest, "invalid_request", "id")
	assertAPIError(t, serve(handler, httptest.NewRequest(http.MethodGet, liveTestPath(unknownNotificationID), nil)),
		http.StatusUpgradeRequired, "upgrade_required", "")
}

func TestLiveStatusSlowClientBoundsBuffer(t *testing.T) {
	readCount, writeCount := 0, 0
	err := writeLiveStatuses(t.Context(), 30*time.Millisecond, domain.StatusPending,
		func(context.Context) (domain.Status, error) {
			readCount++
			return domain.StatusProcessing, nil
		},
		func(ctx context.Context, status domain.Status) error {
			writeCount++
			if status == domain.StatusPending {
				return nil
			}
			<-ctx.Done()
			return ctx.Err()
		})
	if !errors.Is(err, context.DeadlineExceeded) || readCount != 1 || writeCount != 2 {
		t.Fatalf("slow client = %v after %d reads and %d writes", err, readCount, writeCount)
	}
}

func TestLiveStatusPostgres(t *testing.T) {
	repo, dsn := openNotificationTestDatabase(t)
	producer, err := repository.Open(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(producer.Close)
	monitor := connectMilestonePostgres(t, dsn)
	var handler http.Handler = NewHandler(Dependencies{Repository: repo})
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	accepted, err := producer.Create(ctx, testSMS("private status message"), "", "producer")
	if err != nil {
		t.Fatal(err)
	}
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + liveTestPath(accepted.ID)
	missingURL := "ws" + strings.TrimPrefix(server.URL, "http") + liveTestPath(unknownNotificationID)
	conn, response, err := websocket.Dial(ctx, missingURL, nil)
	if conn != nil {
		_ = conn.CloseNow()
	}
	if err == nil || response == nil || response.StatusCode != http.StatusNotFound {
		t.Fatalf("missing stream: response=%v, error=%v", response, err)
	}

	conn, response, err = websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("open status stream: response=%v, error=%v", response, err)
	}
	defer func(c *websocket.Conn) { _ = c.CloseNow() }(conn)
	assertLiveStatus(t, ctx, conn, accepted.ID, domain.StatusPending)

	tx, err := monitor.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "UPDATE notifications SET status = 'cancelled' WHERE id = $1", accepted.ID); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	claim, err := producer.Claim(ctx, domain.ChannelSMS)
	if err != nil || claim.Notification.ID != accepted.ID {
		t.Fatalf("worker claim = %+v, %v", claim, err)
	}
	assertLiveStatus(t, ctx, conn, accepted.ID, domain.StatusProcessing)
	attempt, err := producer.BeginAttempt(ctx, claim)
	if err != nil {
		t.Fatal(err)
	}
	if err := producer.FinishAttempt(ctx, claim, attempt, domain.AttemptResult{
		Outcome: domain.OutcomeAccepted, ProviderMessageID: "provider-private",
	}, time.Time{}); err != nil {
		t.Fatal(err)
	}
	assertLiveStatus(t, ctx, conn, accepted.ID, domain.StatusDelivered)
	if err := conn.Close(websocket.StatusNormalClosure, ""); err != nil {
		t.Fatal(err)
	}
	waitForListeners := func(want int) {
		t.Helper()
		for {
			var count int
			err := monitor.QueryRow(ctx, `
				SELECT count(*) FROM pg_stat_activity WHERE datname = current_database()
					AND application_name = 'insider-live-status'`).Scan(&count)
			if err != nil {
				t.Fatalf("wait for %d listeners: %v", want, err)
			}
			if count == want {
				return
			}
			select {
			case <-ctx.Done():
				t.Fatalf("active listeners = %d, want %d", count, want)
			case <-time.After(15 * time.Millisecond):
			}
		}
	}
	waitForListeners(0)

	conn, response, err = websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("reconnect: response=%v, error=%v", response, err)
	}
	defer func(c *websocket.Conn) { _ = c.CloseNow() }(conn)
	assertLiveStatus(t, ctx, conn, accepted.ID, domain.StatusDelivered)
	waitForListeners(1)
	shutdown, ok := handler.(interface{ ShutdownLive(context.Context) error })
	if !ok {
		t.Fatal("handler has no live shutdown")
	}
	done := make(chan error, 1)
	go func() { done <- shutdown.ShutdownLive(ctx) }()
	if _, _, err := conn.Read(ctx); websocket.CloseStatus(err) != websocket.StatusGoingAway {
		t.Fatalf("shutdown close = %v, want going away", err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	waitForListeners(0)
	conn, response, err = websocket.Dial(ctx, wsURL, nil)
	if conn != nil {
		_ = conn.CloseNow()
	}
	if err == nil || response == nil || response.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("shutdown accepted a new stream: response=%v, error=%v", response, err)
	}
}

func assertLiveStatus(t *testing.T, ctx context.Context, conn *websocket.Conn, id string, status domain.Status) {
	t.Helper()
	kind, payload, err := conn.Read(ctx)
	var message map[string]string
	if err != nil || kind != websocket.MessageText || json.Unmarshal(payload, &message) != nil ||
		len(message) != 2 || message["id"] != id || message["status"] != string(status) {
		t.Fatalf("status frame = %v %s %v, want %s %s", kind, payload, err, id, status)
	}
}
