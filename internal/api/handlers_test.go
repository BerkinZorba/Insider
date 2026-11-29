package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/repository"
	"github.com/BerkinZorba/Insider/internal/testsupport"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
)

const (
	singlePath = "/notifications"
	batchPath  = "/notifications/batches"
	validSMS   = `{"recipient":"+905551234567","channel":"sms","content":"hello","priority":"normal"}`
)

func TestScheduledCreates(t *testing.T) {
	repo, _ := openNotificationTestDatabase(t)
	handler := NewHandler(Dependencies{Repository: repo})
	now, err := repo.DatabaseTime(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	due := now.Add(time.Hour).UTC().Truncate(time.Second)
	scheduled := func(value string) string {
		return strings.TrimSuffix(validSMS, "}") + `,"scheduled_at":` + value + `}`
	}
	post := func(path, body, key string) *httptest.ResponseRecorder {
		r := createRequest(path, body)
		r.Header.Set("Idempotency-Key", key)
		return serve(handler, r)
	}
	for _, raw := range []string{`null`, `42`, `"tomorrow"`, `"2000-01-01T00:00:00Z"`, `"2030-01-01T00:00:00,1Z"`} {
		assertAPIError(t, post(singlePath, scheduled(raw), "bad-schedule"), 400, "invalid_request", "scheduled_at")
	}
	first := post(singlePath, scheduled(fmt.Sprintf("%q", due.Format(time.RFC3339))), "schedule-single")
	var accepted repository.AcceptedNotification
	if err := json.Unmarshal(first.Body.Bytes(), &accepted); first.Code != http.StatusAccepted || err != nil || accepted.Status != domain.StatusScheduled {
		t.Fatalf("scheduled create returned %d %s (%v)", first.Code, first.Body, err)
	}
	path := singlePath + "/" + accepted.ID
	var current struct {
		Status      domain.Status `json:"status"`
		ScheduledAt *time.Time    `json:"scheduled_at"`
	}
	w := serve(handler, httptest.NewRequest(http.MethodGet, path, nil))
	if err := json.Unmarshal(w.Body.Bytes(), &current); w.Code != http.StatusOK || err != nil || current.Status != domain.StatusScheduled || current.ScheduledAt == nil || !current.ScheduledAt.Equal(due) {
		t.Fatalf("scheduled status returned %d %s (%v)", w.Code, w.Body, err)
	}
	if n, err := repo.Get(t.Context(), accepted.ID); err != nil || !n.AvailableAt.Equal(due) {
		t.Fatalf("notification availability = %v, %v, want %v", n.AvailableAt, err, due)
	}
	offset := due.In(time.FixedZone("+03", 3*60*60)).Format(time.RFC3339)
	if replay := post(singlePath, scheduled(fmt.Sprintf("%q", offset)), "schedule-single"); replay.Code != http.StatusAccepted || replay.Body.String() != first.Body.String() {
		t.Fatalf("replay with equivalent instant returned %d %s", replay.Code, replay.Body)
	}
	assertAPIError(t, post(singlePath, scheduled(fmt.Sprintf("%q", due.Add(time.Second).Format(time.RFC3339))), "schedule-single"), 409, "idempotency_conflict", "")

	batch := func(second string) string { return `{"notifications":[` + validSMS + `,` + second + `]}` }
	assertAPIError(t, post(batchPath, batch(scheduled(`"2000-01-01T00:00:00Z"`)), "schedule-batch"), 400, "invalid_request", "notifications[1].scheduled_at")
	w = post(batchPath, batch(scheduled(fmt.Sprintf("%q", due.Format(time.RFC3339)))), "schedule-batch")
	var batchAccepted repository.AcceptedBatch
	if err := json.Unmarshal(w.Body.Bytes(), &batchAccepted); w.Code != http.StatusAccepted || err != nil || len(batchAccepted.NotificationIDs) != 2 {
		t.Fatalf("mixed batch returned %d %s (%v)", w.Code, w.Body, err)
	}
	status := readOK[repository.BatchStatus](t, serve(handler, httptest.NewRequest(http.MethodGet, batchPath+"/"+batchAccepted.BatchID, nil)))
	if status.Counts[domain.StatusPending] != 1 || status.Counts[domain.StatusScheduled] != 1 {
		t.Fatalf("mixed batch counts = %+v", status.Counts)
	}
}

func TestCreateRejectsInvalidRequests(t *testing.T) {
	handler := NewHandler(Dependencies{Repository: notificationStoreStub{t: t}})
	for _, tc := range []struct {
		name, path, body, mediaType, field string
		status                             int
		code                               string
	}{
		{"empty", singlePath, "", "application/json", "", 400, "invalid_request"},
		{"syntax", singlePath, `{"recipient":`, "application/json", "", 400, "invalid_request"},
		{"null", singlePath, "null", "application/json", "", 400, "invalid_request"},
		{"array", singlePath, "[]", "application/json", "", 400, "invalid_request"},
		{"trailing object", singlePath, validSMS + " {}", "application/json", "", 400, "invalid_request"},
		{"trailing garbage", singlePath, validSMS + " x", "application/json", "", 400, "invalid_request"},
		{"unknown field", singlePath, strings.TrimSuffix(validSMS, "}") + `,"unknown":false}`, "application/json", "", 400, "invalid_request"},
		{"wrong key case", singlePath, strings.Replace(validSMS, "recipient", "Recipient", 1), "application/json", "", 400, "invalid_request"},
		{"duplicate field", singlePath, strings.TrimSuffix(validSMS, "}") + `,"content":"other"}`, "application/json", "", 400, "invalid_request"},
		{"wrong type", singlePath, strings.Replace(validSMS, `"hello"`, "42", 1), "application/json", "", 400, "invalid_request"},
		{"invalid UTF-8", singlePath, strings.Replace(validSMS, "hello", "\xff", 1), "application/json", "", 400, "invalid_request"},
		{"NUL", singlePath, strings.Replace(validSMS, "hello", `\u0000`, 1), "application/json", "content", 400, "invalid_request"},
		{"empty batch", batchPath, `{"notifications":[]}`, "application/json", "notifications", 400, "invalid_request"},
		{"missing batch", batchPath, `{}`, "application/json", "notifications", 400, "invalid_request"},
		{"null batch", batchPath, `{"notifications":null}`, "application/json", "notifications", 400, "invalid_request"},
		{"wrong member type", batchPath, `{"notifications":[` + validSMS + `,null]}`, "application/json", "notifications[1]", 400, "invalid_request"},
		{"unknown member field", batchPath, `{"notifications":[` + validSMS + `,{"extra":true}]}`, "application/json", "notifications[1]", 400, "invalid_request"},
		{"too many members", batchPath, batchPayload(1001), "application/json", "notifications", 400, "invalid_request"},
		{"missing media type", singlePath, validSMS, "", "", 415, "unsupported_media_type"},
		{"wrong media type", singlePath, validSMS, "text/plain", "", 415, "unsupported_media_type"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			if tc.mediaType != "" {
				r.Header.Set("Content-Type", tc.mediaType)
			}
			w := serve(handler, r)
			assertAPIError(t, w, tc.status, tc.code, tc.field)
		})
	}
}

func TestCreateValidatesHeaders(t *testing.T) {
	handler := NewHandler(Dependencies{Repository: notificationStoreStub{t: t}})
	for _, name := range []string{"Idempotency-Key", "X-Correlation-ID"} {
		for _, values := range [][]string{{""}, {"bad value"}, {"é"}, {strings.Repeat("a", 129)}, {"one", "two"}} {
			t.Run(fmt.Sprintf("%s=%q", name, values), func(t *testing.T) {
				r := createRequest(singlePath, validSMS)
				r.Header[http.CanonicalHeaderKey(name)] = values
				w := serve(handler, r)
				assertAPIError(t, w, 400, "invalid_request", name)
				if got := w.Header().Get("X-Correlation-ID"); got == "" || got == values[0] {
					t.Errorf("invalid request lacks a usable correlation ID: %q", got)
				}
			})
		}
	}
}

func TestCreateEnforcesBodyByteLimit(t *testing.T) {
	const limit = 128 << 20
	handler := NewHandler(Dependencies{Repository: notificationStoreStub{t: t, allow: true}})
	for _, extra := range []int64{0, 1} {
		t.Run(fmt.Sprint(extra), func(t *testing.T) {
			// The four-byte character distinguishes the transport byte limit from
			// the content's Unicode character limits. Stream the padding to
			// exercise an unknown Content-Length without allocating it here.
			payload := strings.Replace(validSMS, "hello", "🙂", 1)
			padding := io.LimitReader(spaceReader{}, limit-int64(len(payload))+extra)
			r := httptest.NewRequest(http.MethodPost, singlePath, io.MultiReader(strings.NewReader(payload), padding))
			r.Header.Set("Content-Type", "application/json; charset=utf-8")
			w := serve(handler, r)
			if extra == 0 {
				if w.Code != http.StatusAccepted {
					t.Fatalf("at byte limit: %d %s", w.Code, w.Body)
				}
				return
			}
			assertAPIError(t, w, 413, "payload_too_large", "")
		})
	}
}

type spaceReader struct{}

func (spaceReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = ' '
	}
	return len(p), nil
}

func TestCreateStorageErrors(t *testing.T) {
	for _, path := range []string{singlePath, batchPath} {
		t.Run(path, func(t *testing.T) {
			body := validSMS
			if path == batchPath {
				body = batchPayload(1)
			}
			handler := NewHandler(Dependencies{Repository: notificationStoreStub{t: t, allow: true, err: errors.New("private SQL detail")}})
			w := serve(handler, createRequest(path, body))
			assertAPIError(t, w, 503, "unavailable", "")
			if strings.Contains(w.Body.String(), "private SQL detail") {
				t.Fatal("response disclosed the storage error")
			}
		})
	}
}

func TestCreatePostgres(t *testing.T) {
	repo, dsn := openNotificationTestDatabase(t)
	handler := NewHandler(Dependencies{Repository: repo})

	t.Run("invalid member is atomic", func(t *testing.T) {
		r := createRequest(batchPath, `{"notifications":[`+validSMS+`,`+strings.Replace(validSMS, "hello", strings.Repeat("x", 161), 1)+`]}`)
		r.Header.Set("Idempotency-Key", "reusable")
		w := serve(handler, r)
		assertAPIError(t, w, 400, "invalid_request", "notifications[1].content")

		conn, err := pgx.Connect(t.Context(), dsn)
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := conn.Close(t.Context()); err != nil {
				t.Errorf("close PostgreSQL test connection: %v", err)
			}
		}()
		var notifications, batches, keys int
		err = conn.QueryRow(t.Context(), `SELECT
			(SELECT count(*) FROM notifications),
			(SELECT count(*) FROM notification_batches),
			(SELECT count(*) FROM idempotency_keys)`).Scan(&notifications, &batches, &keys)
		if err != nil || notifications != 0 || batches != 0 || keys != 0 {
			t.Fatalf("rejected batch left notifications=%d, batches=%d, keys=%d, query error=%v", notifications, batches, keys, err)
		}
	})

	t.Run("single replays the original acceptance after claim", func(t *testing.T) {
		r := createRequest(singlePath, validSMS)
		r.Header.Set("Idempotency-Key", "reusable")
		originalID := strings.Repeat("x", 124) + "._~-"
		r.Header.Set("X-Correlation-ID", originalID)
		first := serve(handler, r)
		if first.Code != http.StatusAccepted {
			t.Fatalf("single acceptance: %d %s", first.Code, first.Body)
		}
		var accepted repository.AcceptedNotification
		if err := json.Unmarshal(first.Body.Bytes(), &accepted); err != nil {
			t.Fatal(err)
		}
		if accepted.ID == "" || accepted.Status != domain.StatusPending || accepted.CreatedAt.IsZero() ||
			first.Header().Get("Location") != singlePath+"/"+accepted.ID || first.Header().Get("X-Correlation-ID") != originalID {
			t.Fatalf("unexpected acceptance: %d %s %v", first.Code, first.Body, first.Header())
		}
		claim, err := repo.Claim(t.Context(), domain.ChannelSMS)
		if err != nil || claim.Notification.ID != accepted.ID || claim.Notification.Status != domain.StatusProcessing ||
			claim.Notification.CorrelationID != originalID {
			t.Fatalf("worker claim did not update the accepted notification or match its correlation ID: %+v, %v", claim, err)
		}
		r = createRequest(singlePath, `{ "priority":"normal", "content":"hello", "channel":"sms", "recipient":"+905551234567" }`)
		r.Header.Set("Idempotency-Key", "reusable")
		r.Header.Set("X-Correlation-ID", "replay-trace")
		replay := serve(handler, r)
		assertReplay(t, first, replay)
		if replay.Header().Get("X-Correlation-ID") != "replay-trace" {
			t.Errorf("replay should identify the current request: %v", replay.Header())
		}
		r = createRequest(singlePath, strings.Replace(validSMS, "hello", "changed", 1))
		r.Header.Set("Idempotency-Key", "reusable")
		assertAPIError(t, serve(handler, r), 409, "idempotency_conflict", "")
		if _, err := repo.Claim(t.Context(), domain.ChannelSMS); !errors.Is(err, repository.ErrNoClaim) {
			t.Fatalf("replay enqueued another notification: %v", err)
		}
	})

	t.Run("batch boundaries and ordered acceptance", func(t *testing.T) {
		for _, size := range []int{1, 1000} {
			t.Run(fmt.Sprint(size), func(t *testing.T) {
				body := batchPayload(size)
				key := "reusable"
				if size > 1 {
					key = "batch-many"
				}
				r := createRequest(batchPath, body)
				r.Header.Set("Idempotency-Key", key)
				first := serve(handler, r)
				if first.Code != http.StatusAccepted {
					t.Fatalf("batch acceptance: %d %s", first.Code, first.Body)
				}
				var accepted repository.AcceptedBatch
				if err := json.Unmarshal(first.Body.Bytes(), &accepted); err != nil {
					t.Fatal(err)
				}
				if accepted.BatchID == "" || accepted.CreatedAt.IsZero() ||
					len(accepted.NotificationIDs) != size || first.Header().Get("Location") != batchPath+"/"+accepted.BatchID {
					t.Fatalf("unexpected batch acceptance: status=%d, batch=%q, items=%d", first.Code, accepted.BatchID, len(accepted.NotificationIDs))
				}
				for _, index := range []int{0, size - 1} {
					n, err := repo.Get(t.Context(), accepted.NotificationIDs[index])
					if err != nil || n.BatchID == nil || *n.BatchID != accepted.BatchID || n.BatchPosition == nil ||
						int(*n.BatchPosition) != index+1 || n.Content != fmt.Sprint(index) {
						t.Fatalf("accepted ID at position %d: %+v, %v", index, n, err)
					}
				}
				if size == 1 {
					claim, err := repo.Claim(t.Context(), domain.ChannelSMS)
					if err != nil || claim.Notification.ID != accepted.NotificationIDs[0] || claim.Notification.Status != domain.StatusProcessing {
						t.Fatalf("worker claim did not update the batch item: %+v, %v", claim, err)
					}
					r = createRequest(batchPath, body)
					r.Header.Set("Idempotency-Key", key)
					assertReplay(t, first, serve(handler, r))
					r = createRequest(batchPath, batchPayload(2))
					r.Header.Set("Idempotency-Key", key)
					assertAPIError(t, serve(handler, r), 409, "idempotency_conflict", "")
				}
			})
		}
	})
}

func migrateNotificationTestDatabase(t *testing.T, dsn string) {
	t.Helper()
	dir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	source := url.URL{Scheme: "file", Path: dir}
	m, err := migrate.New(source.String(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		sourceErr, databaseErr := m.Close()
		if err := errors.Join(sourceErr, databaseErr); err != nil {
			t.Error(err)
		}
	}()
	if err := m.Up(); err != nil {
		t.Fatal(err)
	}
}

func batchPayload(size int) string {
	items := make([]string, size)
	for i := range items {
		items[i] = strings.Replace(validSMS, "hello", fmt.Sprint(i), 1)
	}
	return `{"notifications":[` + strings.Join(items, ",") + `]}`
}

func createRequest(path, body string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	return r
}

func serve(handler http.Handler, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}

func assertAPIError(t *testing.T, w *httptest.ResponseRecorder, status int, code, field string) {
	t.Helper()
	var body struct {
		Code          string `json:"code"`
		Message       string `json:"message"`
		CorrelationID string `json:"correlation_id"`
		Field         string `json:"field"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &body)
	if w.Code != status || err != nil || body.Code != code || body.Message == "" || body.CorrelationID == "" ||
		body.CorrelationID != w.Header().Get("X-Correlation-ID") || (field != "" && body.Field != field) ||
		w.Header().Get("Content-Type") != "application/json" || w.Header().Get("Location") != "" {
		t.Fatalf("response = %d %s %v, want %d with code %s and field %q", w.Code, w.Body, w.Header(), status, code, field)
	}
}

func assertReplay(t *testing.T, first, replay *httptest.ResponseRecorder) {
	t.Helper()
	if replay.Code != 202 || !bytes.Equal(first.Body.Bytes(), replay.Body.Bytes()) ||
		first.Header().Get("Location") != replay.Header().Get("Location") {
		t.Fatalf("replay differs from first acceptance: %d %s %v", replay.Code, replay.Body, replay.Header())
	}
}

type notificationStoreStub struct {
	t            *testing.T
	allow        bool
	err          error
	notification domain.Notification
	batch        repository.BatchStatus
}

func (s notificationStoreStub) Create(context.Context, domain.CreateInput, string, string) (repository.AcceptedNotification, error) {
	s.t.Helper()
	if !s.allow {
		s.t.Error("invalid request reached the repository")
	}
	return repository.AcceptedNotification{
		ID: "47ca4493-e3f9-4df3-bd71-d07e600c58c5", Status: domain.StatusPending, CreatedAt: time.Unix(0, 0).UTC(),
	}, s.err
}

func (s notificationStoreStub) CreateBatch(context.Context, []domain.CreateInput, string, string) (repository.AcceptedBatch, error) {
	s.t.Helper()
	if !s.allow {
		s.t.Error("invalid batch reached the repository")
	}
	return repository.AcceptedBatch{
		BatchID:         "5765d512-ae12-4d83-8a92-ed2553e93e21",
		NotificationIDs: []string{"47ca4493-e3f9-4df3-bd71-d07e600c58c5"},
		CreatedAt:       time.Unix(0, 0).UTC(),
	}, s.err
}

const unknownNotificationID = "00000000-0000-4000-8000-000000000001"

func TestStatusAndCancelPostgres(t *testing.T) {
	repo, _ := openNotificationTestDatabase(t)
	handler := NewHandler(Dependencies{Repository: repo})
	batch, err := repo.CreateBatch(t.Context(), []domain.CreateInput{testSMS("first"), testSMS("second")}, "", "stored-trace")
	if err != nil {
		t.Fatal(err)
	}
	id := batch.NotificationIDs[0]
	path := singlePath + "/" + id
	r := httptest.NewRequest(http.MethodGet, singlePath+"/"+strings.ToUpper(id), nil)
	r.Header.Set("X-Correlation-ID", "status-trace")
	w := serve(handler, r)
	record := readOK[struct {
		ID           string          `json:"id"`
		BatchID      string          `json:"batch_id"`
		Recipient    string          `json:"recipient"`
		Channel      domain.Channel  `json:"channel"`
		Content      string          `json:"content"`
		Priority     domain.Priority `json:"priority"`
		Status       domain.Status   `json:"status"`
		AttemptCount *int            `json:"attempt_count"`
		CreatedAt    time.Time       `json:"created_at"`
		UpdatedAt    time.Time       `json:"updated_at"`
	}](t, w)
	if record.ID != id || record.BatchID != batch.BatchID || record.Recipient != "+905551234567" ||
		record.Channel != domain.ChannelSMS || record.Content != "first" || record.Priority != domain.PriorityNormal ||
		record.Status != domain.StatusPending || record.AttemptCount == nil || *record.AttemptCount != 0 ||
		!record.CreatedAt.Equal(batch.CreatedAt) || !record.UpdatedAt.Equal(record.CreatedAt) ||
		w.Header().Get("X-Correlation-ID") != "status-trace" {
		t.Fatalf("unexpected notification status: %s", w.Body)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &fields); err != nil || len(fields) != 10 {
		t.Fatalf("unexpected public fields: %s", w.Body)
	}

	batchStatusPath := batchPath + "/" + batch.BatchID
	initial := readOK[repository.BatchStatus](t, serve(handler, httptest.NewRequest(http.MethodGet, batchStatusPath, nil)))
	if initial.BatchID != batch.BatchID || initial.Status != repository.BatchInProgress || initial.Total != 2 ||
		len(initial.Counts) != 8 || initial.Counts[domain.StatusPending] != 2 || !initial.CreatedAt.Equal(batch.CreatedAt) {
		t.Fatalf("initial batch status: %+v", initial)
	}

	cancel := func(id string) *httptest.ResponseRecorder {
		return serve(handler, httptest.NewRequest(http.MethodPost, singlePath+"/"+id+"/cancel", nil))
	}
	firstCancel := cancel(id)
	cancelled := readOK[struct {
		ID     string        `json:"id"`
		Status domain.Status `json:"status"`
	}](t, firstCancel)
	if cancelled.ID != id || cancelled.Status != domain.StatusCancelled {
		t.Fatalf("unexpected cancellation: %s", firstCancel.Body)
	}
	repeat := cancel(id)
	if repeat.Code != http.StatusOK || !bytes.Equal(firstCancel.Body.Bytes(), repeat.Body.Bytes()) {
		t.Fatalf("repeated cancellation changed the representation: %d %s", repeat.Code, repeat.Body)
	}
	readOK[json.RawMessage](t, cancel(batch.NotificationIDs[1]))
	finished := readOK[repository.BatchStatus](t, serve(handler, httptest.NewRequest(http.MethodGet, batchStatusPath, nil)))
	if finished.Status != repository.BatchCompleted || finished.Total != 2 ||
		finished.Counts[domain.StatusPending] != 0 || finished.Counts[domain.StatusCancelled] != 2 {
		t.Fatalf("completed batch status: %+v", finished)
	}

	accepted, err := repo.Create(t.Context(), testSMS("claim first"), "", "test")
	if err != nil {
		t.Fatal(err)
	}
	claim, err := repo.Claim(t.Context(), domain.ChannelSMS)
	if err != nil || claim.Notification.ID != accepted.ID {
		t.Fatalf("claim = %+v, %v", claim, err)
	}
	assertAPIError(t, cancel(accepted.ID), http.StatusConflict, "illegal_state", "")
	current := readOK[map[string]json.RawMessage](t, serve(handler, httptest.NewRequest(http.MethodGet, singlePath+"/"+accepted.ID, nil)))
	if string(current["status"]) != `"processing"` || len(current) != 9 {
		t.Fatalf("unexpected public representation of a claimed notification: %v", current)
	}
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, singlePath + "/" + unknownNotificationID},
		{http.MethodGet, batchPath + "/" + unknownNotificationID},
		{http.MethodPost, singlePath + "/" + unknownNotificationID + "/cancel"},
	} {
		assertAPIError(t, serve(handler, httptest.NewRequest(tc.method, tc.path, nil)), http.StatusNotFound, "not_found", "")
	}

	got := readOK[struct {
		Status domain.Status `json:"status"`
	}](t, serve(handler, httptest.NewRequest(http.MethodGet, path, nil)))
	if got.Status != domain.StatusCancelled {
		t.Fatalf("status after cancellation = %s", got.Status)
	}
}

func TestCancelRacePostgres(t *testing.T) {
	repo, _ := openNotificationTestDatabase(t)
	handler := NewHandler(Dependencies{Repository: repo})
	for i := range 4 {
		accepted, err := repo.Create(t.Context(), testSMS("race"), "", "test")
		if err != nil {
			t.Fatal(err)
		}
		start := make(chan struct{})
		type claimResult struct {
			claim domain.Claim
			err   error
		}
		claims := make(chan claimResult, 1)
		responses := make(chan *httptest.ResponseRecorder, 1)
		go func() {
			<-start
			claim, err := repo.Claim(t.Context(), domain.ChannelSMS)
			claims <- claimResult{claim, err}
		}()
		go func() {
			<-start
			responses <- serve(handler, httptest.NewRequest(http.MethodPost, singlePath+"/"+accepted.ID+"/cancel", nil))
		}()
		close(start)

		result, response := <-claims, <-responses
		switch {
		case result.err == nil && result.claim.Notification.ID == accepted.ID:
			assertAPIError(t, response, http.StatusConflict, "illegal_state", "")
		case errors.Is(result.err, repository.ErrNoClaim):
			cancelled := readOK[struct {
				ID     string        `json:"id"`
				Status domain.Status `json:"status"`
			}](t, response)
			if cancelled.ID != accepted.ID || cancelled.Status != domain.StatusCancelled {
				t.Fatalf("race %d cancellation: %s", i, response.Body)
			}
		default:
			t.Fatalf("race %d claim = %+v, %v", i, result.claim, result.err)
		}
	}
}

func TestStatusInvalidAndUnavailable(t *testing.T) {
	handler := NewHandler(Dependencies{Repository: notificationStoreStub{t: t, err: errors.New("private database detail")}})
	for _, tc := range []struct{ method, base, suffix, field string }{
		{http.MethodGet, singlePath, "", "id"},
		{http.MethodGet, batchPath, "", "batch_id"},
		{http.MethodPost, singlePath, "/cancel", "id"},
	} {
		t.Run(tc.method+tc.base+tc.suffix, func(t *testing.T) {
			for _, badID := range []string{"invalid", strings.ReplaceAll(unknownNotificationID, "-", ""), "extra%2Fsegment"} {
				w := serve(handler, httptest.NewRequest(tc.method, tc.base+"/"+badID+tc.suffix, nil))
				assertAPIError(t, w, http.StatusBadRequest, "invalid_request", tc.field)
			}
			path := tc.base + "/" + unknownNotificationID + tc.suffix
			r := httptest.NewRequest(tc.method, path, nil)
			r.Header.Set("X-Correlation-ID", "invalid trace")
			assertAPIError(t, serve(handler, r), http.StatusBadRequest, "invalid_request", "X-Correlation-ID")
			assertUnavailable(t, serve(handler, httptest.NewRequest(tc.method, path, nil)))
		})
	}
}

func TestListInvalidAndUnavailable(t *testing.T) {
	handler := NewHandler(Dependencies{Repository: notificationStoreStub{t: t, err: errors.New("private database detail")}})
	for _, tc := range []struct{ query, field string }{
		{"status=", "status"},
		{"status=unknown", "status"},
		{"status=pending&status=pending", "status"},
		{"channel=mail", "channel"},
		{"batch_id=invalid", "batch_id"},
		{"limit=", "limit"},
		{"limit=0", "limit"},
		{"limit=101", "limit"},
		{"limit=1.5", "limit"},
		{"created_from=2026-01-02", "created_from"},
		{"created_from=2026-01-02T1:00:00Z", "created_from"},
		{"created_before=2026-01-02T01:00:00", "created_before"},
		{"created_before=2026-01-02T01:00:00%2B24:00", "created_before"},
		{"created_from=2026-01-02T01:00:00Z&created_before=2026-01-02T01:00:00Z", "created_before"},
		{"created_from=2026-01-03T01:00:00Z&created_before=2026-01-02T01:00:00Z", "created_before"},
		{"cursor=", "cursor"},
		{"cursor=e30", "cursor"},
		{"cursor=e30%3D", "cursor"},
		{"cursor=" + strings.Repeat("a", 513), "cursor"},
		{"channel=%ZZ", ""},
	} {
		t.Run(tc.query, func(t *testing.T) {
			w := serve(handler, httptest.NewRequest(http.MethodGet, singlePath+"?"+tc.query, nil))
			assertAPIError(t, w, http.StatusBadRequest, "invalid_request", tc.field)
		})
	}
	assertUnavailable(t, serve(handler, httptest.NewRequest(http.MethodGet, singlePath, nil)))
}

func TestListPostgres(t *testing.T) {
	repo, dsn := openNotificationTestDatabase(t)
	handler := NewHandler(Dependencies{Repository: repo})
	inputs := []domain.CreateInput{
		testSMS("tie 1"), testSMS("tie 2"), testSMS("tie 3"), testSMS("lower bound"),
		testSMS("upper bound"), testSMS("cancelled"),
		{Recipient: "reader@example.com", Channel: domain.ChannelEmail, Content: "other channel", Priority: domain.PriorityNormal},
	}
	batch, err := repo.CreateBatch(t.Context(), inputs, "", "test")
	if err != nil {
		t.Fatal(err)
	}
	outside, err := repo.Create(t.Context(), testSMS("outside the batch"), "", "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Cancel(t.Context(), batch.NotificationIDs[5]); err != nil {
		t.Fatal(err)
	}

	tied := time.Date(2026, time.April, 15, 12, 0, 0, 123456000, time.UTC)
	lower, upper := tied.Add(-time.Second), tied.Add(time.Second)
	conn, err := pgx.Connect(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := conn.Close(t.Context()); err != nil {
			t.Errorf("close PostgreSQL test connection: %v", err)
		}
	}()
	for i, id := range append(append([]string(nil), batch.NotificationIDs...), outside.ID) {
		createdAt := tied
		switch i {
		case 3:
			createdAt = lower
		case 4:
			createdAt = upper
		}
		if _, err := conn.Exec(t.Context(), "UPDATE notifications SET created_at = $1 WHERE id = $2", createdAt, id); err != nil {
			t.Fatal(err)
		}
	}
	query := url.Values{
		"status":         {"pending"},
		"channel":        {"sms"},
		"batch_id":       {batch.BatchID},
		"created_from":   {lower.Format(time.RFC3339Nano)},
		"created_before": {upper.Format(time.RFC3339Nano)},
		"limit":          {"2"},
	}
	type listPage struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		NextCursor string `json:"next_cursor"`
	}
	request := func(values url.Values) *http.Request {
		return httptest.NewRequest(http.MethodGet, singlePath+"?"+values.Encode(), nil)
	}
	first := readOK[listPage](t, serve(handler, request(query)))
	if len(first.Items) != 2 || first.NextCursor == "" || len(first.NextCursor) > 512 ||
		strings.ContainsAny(first.NextCursor, "=+/") {
		t.Fatalf("invalid first page: %+v", first)
	}
	query.Set("cursor", first.NextCursor)
	for _, tc := range []struct{ field, value string }{
		{"status", "cancelled"}, {"channel", "email"}, {"batch_id", unknownNotificationID},
		{"created_from", lower.Add(-time.Second).Format(time.RFC3339Nano)},
		{"created_before", upper.Add(time.Second).Format(time.RFC3339Nano)},
	} {
		original := query.Get(tc.field)
		query.Set(tc.field, tc.value)
		assertAPIError(t, serve(handler, request(query)), http.StatusBadRequest, "invalid_request", "cursor")
		query.Set(tc.field, original)
	}

	query.Set("batch_id", strings.ToUpper(batch.BatchID))
	query.Set("created_from", lower.In(time.FixedZone("", 3*60*60)).Format(time.RFC3339Nano))
	query.Set("limit", "1")
	second := readOK[listPage](t, serve(handler, request(query)))
	if len(second.Items) != 1 || second.NextCursor == "" || second.NextCursor == first.NextCursor {
		t.Fatalf("invalid second page: %+v", second)
	}
	query.Set("cursor", second.NextCursor)
	lastResponse := serve(handler, request(query))
	last := readOK[listPage](t, lastResponse)
	if len(last.Items) != 1 || last.NextCursor != "" || bytes.Contains(lastResponse.Body.Bytes(), []byte("next_cursor")) {
		t.Fatalf("invalid final page: %s", lastResponse.Body)
	}

	expected := append([]string(nil), batch.NotificationIDs[:3]...)
	slices.SortFunc(expected, func(a, b string) int { return strings.Compare(b, a) })
	expected = append(expected, batch.NotificationIDs[3])
	got := []string{first.Items[0].ID, first.Items[1].ID, second.Items[0].ID, last.Items[0].ID}
	if !slices.Equal(got, expected) {
		t.Fatalf("paginated IDs = %v, want %v", got, expected)
	}

	empty := readOK[listPage](t, serve(handler, request(url.Values{"batch_id": {unknownNotificationID}})))
	if empty.Items == nil || len(empty.Items) != 0 || empty.NextCursor != "" {
		t.Fatalf("empty page = %+v", empty)
	}
}

func openNotificationTestDatabase(t *testing.T) (*repository.Postgres, string) {
	t.Helper()
	dsn := testsupport.StartPostgres(t).NewDatabase(t)
	migrateNotificationTestDatabase(t, dsn)
	repo, err := repository.Open(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	return repo, dsn
}

func testSMS(content string) domain.CreateInput {
	return domain.CreateInput{Recipient: "+905551234567", Channel: domain.ChannelSMS, Content: content, Priority: domain.PriorityNormal}
}

func readOK[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var result T
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/json" || w.Header().Get("X-Correlation-ID") == "" {
		t.Fatalf("expected a JSON 200 response with correlation ID, got %d %s %v", w.Code, w.Body, w.Header())
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode successful response: %v", err)
	}
	return result
}

func assertUnavailable(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	assertAPIError(t, w, http.StatusServiceUnavailable, "unavailable", "")
	if strings.Contains(w.Body.String(), "private database detail") {
		t.Fatalf("response disclosed the storage error: %s", w.Body)
	}
}

func (s notificationStoreStub) Get(context.Context, string) (domain.Notification, error) {
	return s.notification, s.err
}

func (s notificationStoreStub) CreateTemplate(context.Context, string, domain.Channel, string) (repository.Template, error) {
	s.t.Helper()
	s.t.Fatal("unexpected template creation")
	return repository.Template{}, nil
}

func (s notificationStoreStub) GetBatch(context.Context, string) (repository.BatchStatus, error) {
	return s.batch, s.err
}

func (s notificationStoreStub) Cancel(context.Context, string) (domain.Notification, error) {
	return s.notification, s.err
}

func (s notificationStoreStub) List(context.Context, repository.ListFilter, *repository.ListCursor, int) (repository.NotificationPage, error) {
	return repository.NotificationPage{Items: []domain.Notification{s.notification}}, s.err
}

func (s notificationStoreStub) ListDeadLetters(context.Context, *repository.DeadLetterCursor, int) (repository.DeadLetterPage, error) {
	return repository.DeadLetterPage{}, s.err
}

func (s notificationStoreStub) ReplayDeadLetter(context.Context, string, string, string) (repository.AcceptedReplay, error) {
	return repository.AcceptedReplay{}, s.err
}

func (s notificationStoreStub) WatchStatus(context.Context, string) (domain.Status, *repository.StatusStream, error) {
	return "", nil, s.err
}
