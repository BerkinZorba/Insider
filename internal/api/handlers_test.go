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

func TestCreateRejectsInvalidRequests(t *testing.T) {
	handler := NewHandler(Dependencies{Repository: createStoreStub{t: t}})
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
	handler := NewHandler(Dependencies{Repository: createStoreStub{t: t}})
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
	handler := NewHandler(Dependencies{Repository: createStoreStub{t: t, allow: true}})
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
			handler := NewHandler(Dependencies{Repository: createStoreStub{t: t, allow: true, err: errors.New("private SQL detail")}})
			w := serve(handler, createRequest(path, body))
			assertAPIError(t, w, 503, "unavailable", "")
			if strings.Contains(w.Body.String(), "private SQL detail") {
				t.Fatal("response disclosed the storage error")
			}
		})
	}
}

func TestCreatePostgres(t *testing.T) {
	dsn := testsupport.StartPostgres(t).NewDatabase(t)
	migrateCreateDatabase(t, dsn)
	repo, err := repository.Open(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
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
		defer conn.Close(t.Context())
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

func migrateCreateDatabase(t *testing.T, dsn string) {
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

type createStoreStub struct {
	t     *testing.T
	allow bool
	err   error
}

func (s createStoreStub) Create(context.Context, domain.CreateInput, string, string) (repository.AcceptedNotification, error) {
	s.t.Helper()
	if !s.allow {
		s.t.Error("invalid request reached the repository")
	}
	return repository.AcceptedNotification{
		ID: "47ca4493-e3f9-4df3-bd71-d07e600c58c5", Status: domain.StatusPending, CreatedAt: time.Unix(0, 0).UTC(),
	}, s.err
}

func (s createStoreStub) CreateBatch(context.Context, []domain.CreateInput, string, string) (repository.AcceptedBatch, error) {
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
