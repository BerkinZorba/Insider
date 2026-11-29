package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/jackc/pgx/v5"
)

const dlqPath = "/dlq"

func TestDLQValidation(t *testing.T) {
	handler := NewHandler(Dependencies{Repository: notificationStoreStub{t: t}})
	for _, tc := range []struct {
		method, path, field string
		keys                []string
	}{
		{http.MethodGet, dlqPath + "?limit=0", "limit", nil},
		{http.MethodGet, dlqPath + "?limit=1&limit=2", "limit", nil},
		{http.MethodGet, dlqPath + "?cursor=invalid", "cursor", nil},
		{http.MethodPost, dlqPath + "/invalid/replay", "id", []string{"valid"}},
		{http.MethodPost, dlqPath + "/" + unknownNotificationID + "/replay", idempotencyKey, nil},
		{http.MethodPost, dlqPath + "/" + unknownNotificationID + "/replay", idempotencyKey, []string{"invalid key"}},
		{http.MethodPost, dlqPath + "/" + unknownNotificationID + "/replay", idempotencyKey, []string{"one", "two"}},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		for _, key := range tc.keys {
			r.Header.Add(idempotencyKey, key)
		}
		assertAPIError(t, serve(handler, r), http.StatusBadRequest, "invalid_request", tc.field)
	}
}

func TestDLQPostgres(t *testing.T) {
	repo, dsn := openNotificationTestDatabase(t)
	conn := connectMilestonePostgres(t, dsn)
	handler := NewHandler(Dependencies{Repository: repo})
	original, err := repo.CreateBatch(t.Context(), []domain.CreateInput{
		testSMS("frozen content"), testSMS("other failed"), testSMS("ambiguous"), testSMS("pending"),
	}, "shared-key", "original")
	if err != nil {
		t.Fatal(err)
	}
	first, other, ambiguous, pending := original.NotificationIDs[0], original.NotificationIDs[1], original.NotificationIDs[2], original.NotificationIDs[3]
	if _, err := repo.Create(t.Context(), testSMS("single scope"), "shared-key", "original"); err != nil {
		t.Fatal(err)
	}
	for _, id := range original.NotificationIDs[:3] {
		execMilestoneSQL(t, conn, `
			UPDATE notifications SET status = 'failed', failure_reason = 'provider_rejected', attempt_count = 1,
				dead_lettered_at = '2026-04-15 12:00:01Z'
			WHERE id = $1`, id)
		outcome := domain.OutcomePermanent
		if id == ambiguous {
			outcome = domain.OutcomeUnknown
		}
		execMilestoneSQL(t, conn, `
			INSERT INTO delivery_attempts (notification_id, attempt_no, lease_token, finished_at, outcome)
			VALUES ($1, 1, gen_random_uuid(), now(), $2)`, id, outcome)
	}
	execMilestoneSQL(t, conn, `UPDATE notifications SET dead_lettered_at = '2026-04-15 12:00:02Z' WHERE id = $1`, first)

	t.Run("list cursor uses dead letter time and UUID", func(t *testing.T) {
		type page struct {
			Items []struct {
				ID             string        `json:"id"`
				DeadLetteredAt time.Time     `json:"dead_lettered_at"`
				Status         domain.Status `json:"status"`
			} `json:"items"`
			Next string `json:"next_cursor"`
		}
		list := func(query string) page {
			return readOK[page](t, serve(handler, httptest.NewRequest(http.MethodGet, dlqPath+query, nil)))
		}
		var got []string
		query := "?limit=1"
		for range 3 {
			p := list(query)
			if len(p.Items) != 1 || p.Items[0].Status != domain.StatusFailed || p.Items[0].DeadLetteredAt.IsZero() {
				t.Fatalf("unexpected page %+v", p)
			}
			got = append(got, p.Items[0].ID)
			if (len(got) < 3) != (p.Next != "") {
				t.Fatalf("unexpected cursor after %v: %q", got, p.Next)
			}
			query = "?limit=1&cursor=" + url.QueryEscape(p.Next)
		}
		tied := []string{other, ambiguous}
		slices.SortFunc(tied, func(a, b string) int { return strings.Compare(b, a) })
		if want := append([]string{first}, tied...); !slices.Equal(got, want) {
			t.Fatalf("list order = %v, want %v", got, want)
		}
	})

	replay := func(id, key string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, dlqPath+"/"+id+"/replay", nil)
		r.Header.Set(idempotencyKey, key)
		r.Header.Set(correlationHeader, "replay-trace")
		return serve(handler, r)
	}
	t.Run("reject unsafe or absent source", func(t *testing.T) {
		assertAPIError(t, replay(ambiguous, "ambiguous"), http.StatusConflict, "illegal_state", "")
		assertAPIError(t, replay(pending, "pending"), http.StatusConflict, "illegal_state", "")
		assertAPIError(t, replay(unknownNotificationID, "missing"), http.StatusNotFound, "not_found", "")
		execMilestoneSQL(t, conn, "UPDATE notifications SET failure_reason = 'delivery_unknown' WHERE id = $1", ambiguous)
		execMilestoneSQL(t, conn, "DELETE FROM delivery_attempts WHERE notification_id = $1", ambiguous)
		assertAPIError(t, replay(ambiguous, "legacy-unknown"), http.StatusConflict, "illegal_state", "")
	})

	t.Run("commit failure rolls back the replacement and reservation", func(t *testing.T) {
		execMilestoneSQL(t, conn, `
			CREATE FUNCTION reject_replay_commit() RETURNS trigger LANGUAGE plpgsql AS $$
			BEGIN RAISE EXCEPTION 'injected commit failure'; END;
			$$;
			CREATE CONSTRAINT TRIGGER fail_replay_commit
			AFTER UPDATE ON idempotency_keys DEFERRABLE INITIALLY DEFERRED
			FOR EACH ROW WHEN (NEW.operation = 'dlq_replay')
			EXECUTE FUNCTION reject_replay_commit()`)
		w := replay(other, "retry-rollback")
		assertAPIError(t, w, http.StatusServiceUnavailable, "unavailable", "")
		var jobs, keys int
		if err := conn.QueryRow(t.Context(), `
			SELECT (SELECT count(*) FROM notifications WHERE replay_of = $1),
				(SELECT count(*) FROM idempotency_keys WHERE key = 'retry-rollback')`, other).Scan(&jobs, &keys); err != nil {
			t.Fatal(err)
		}
		if jobs != 0 || keys != 0 {
			t.Fatalf("failed commit left %d replacements and %d keys", jobs, keys)
		}
		execMilestoneSQL(t, conn, "DROP TRIGGER fail_replay_commit ON idempotency_keys")
		if w := replay(other, "retry-rollback"); w.Code != http.StatusAccepted {
			t.Fatalf("could not retry rolled-back key: %d %s", w.Code, w.Body)
		}
	})

	t.Run("concurrent replay resets attempts and preserves history", func(t *testing.T) {
		responses := make([]*httptest.ResponseRecorder, 6)
		var group sync.WaitGroup
		for i := range responses {
			group.Go(func() { responses[i] = replay(first, "shared-key") })
		}
		group.Wait()
		w := responses[0]
		var accepted struct {
			ID       string        `json:"id"`
			ReplayOf string        `json:"replay_of"`
			Status   domain.Status `json:"status"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &accepted); err != nil || w.Code != http.StatusAccepted ||
			accepted.ID == first || accepted.ReplayOf != first || accepted.Status != domain.StatusPending ||
			w.Header().Get("Location") != singlePath+"/"+accepted.ID {
			t.Fatalf("acceptance = %d %s %v", w.Code, w.Body, w.Header())
		}
		for _, retry := range responses[1:] {
			if retry.Code != w.Code || !bytes.Equal(retry.Body.Bytes(), w.Body.Bytes()) ||
				retry.Header().Get("Location") != w.Header().Get("Location") {
				t.Fatalf("concurrent replay yielded %d %s %v, first %s", retry.Code, retry.Body, retry.Header(), w.Body)
			}
		}
		assertAPIError(t, replay(other, "shared-key"), http.StatusConflict, "idempotency_conflict", "")
		n, err := repo.Get(t.Context(), accepted.ID)
		if err != nil || n.Content != "frozen content" || n.AttemptCount != 0 || n.Status != domain.StatusPending ||
			n.BatchID != nil || n.ScheduledAt != nil || n.FailureReason != nil || n.CorrelationID != "replay-trace" {
			t.Fatalf("replacement = %+v, %v", n, err)
		}
		record := readOK[map[string]json.RawMessage](t, serve(handler, httptest.NewRequest(http.MethodGet, singlePath+"/"+accepted.ID, nil)))
		if string(record["replay_of"]) != fmt.Sprintf("%q", first) {
			t.Fatalf("replacement status lacks provenance: %v", record)
		}
		var replacements, oldAttempts, newAttempts int
		if err := conn.QueryRow(t.Context(), `
			SELECT (SELECT count(*) FROM notifications WHERE replay_of = $1),
				(SELECT count(*) FROM delivery_attempts WHERE notification_id = $1 AND outcome = 'permanent'),
				(SELECT count(*) FROM delivery_attempts WHERE notification_id = $2)`, first, accepted.ID).
			Scan(&replacements, &oldAttempts, &newAttempts); err != nil {
			t.Fatal(err)
		}
		old, err := repo.Get(t.Context(), first)
		if err != nil || replacements != 1 || oldAttempts != 1 || newAttempts != 0 ||
			old.Status != domain.StatusFailed || old.AttemptCount != 1 {
			t.Fatalf("history changed: replacements=%d old attempts=%d new attempts=%d source=%+v err=%v",
				replacements, oldAttempts, newAttempts, old, err)
		}
		if _, err := repo.Cancel(t.Context(), accepted.ID); err != nil {
			t.Fatal(err)
		}
		if retry := replay(strings.ToUpper(first), "shared-key"); retry.Code != w.Code || !bytes.Equal(retry.Body.Bytes(), w.Body.Bytes()) {
			t.Fatalf("replay after state change yielded %d %s, first %s", retry.Code, retry.Body, w.Body)
		}
	})
}

func TestContractDLQ(t *testing.T) {
	doc, router := loadContract(t)
	for _, tc := range []struct{ method, path, operation string }{
		{http.MethodGet, dlqPath + "?limit=1", "listDeadLetters"},
		{http.MethodPost, dlqPath + "/" + unknownNotificationID + "/replay", "replayDeadLetter"},
	} {
		r := httptest.NewRequest(tc.method, doc.Servers[0].URL+tc.path, nil)
		route, params, err := router.FindRoute(r)
		if err != nil || route.Operation.OperationID != tc.operation {
			t.Fatalf("unexpected OpenAPI operation %v, %v", route, err)
		}
		input := &openapi3filter.RequestValidationInput{Request: r, PathParams: params, Route: route}
		if tc.method == http.MethodPost {
			if err := openapi3filter.ValidateRequest(t.Context(), input); err == nil {
				t.Fatal("contract accepted missing replay key")
			}
			r.Header.Set(idempotencyKey, "test")
		}
		if err := openapi3filter.ValidateRequest(t.Context(), input); err != nil {
			t.Fatal(err)
		}
	}
}

func connectMilestonePostgres(t *testing.T, dsn string) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := conn.Close(ctx); err != nil {
			t.Error(err)
		}
	})
	return conn
}

func execMilestoneSQL(t *testing.T, conn *pgx.Conn, sql string, args ...any) {
	t.Helper()
	if _, err := conn.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}
