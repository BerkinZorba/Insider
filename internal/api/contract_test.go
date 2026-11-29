package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/repository"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/legacy"
)

func TestContractCreate(t *testing.T) {
	doc, router := loadContract(t)

	handler := NewHandler(Dependencies{Repository: notificationStoreStub{t: t, allow: true}})
	for _, tc := range []struct {
		name, path, operation, body string
		valid                       bool
	}{
		{"one SMS", singlePath, "createNotification", validSMS, true},
		{"one email", singlePath, "createNotification", `{"recipient":"name@example.com","channel":"email","priority":"low","content":"hello"}`, true},
		{"push at max length", singlePath, "createNotification", `{"recipient":"token","channel":"push","priority":"high","content":"` + strings.Repeat("界", 200) + `"}`, true},
		{"unknown field", singlePath, "createNotification", strings.TrimSuffix(validSMS, "}") + `,"extra":true}`, false},
		{"batch of one", batchPath, "createBatch", batchPayload(1), true},
		{"batch over capacity", batchPath, "createBatch", batchPayload(1001), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := createRequest(doc.Servers[0].URL+tc.path, tc.body)
			r.Header.Set("Idempotency-Key", "contract-key")
			r.Header.Set("X-Correlation-ID", "contract-trace")
			route, params, err := router.FindRoute(r)
			if err != nil || route.Operation.OperationID != tc.operation {
				t.Fatalf("unexpected OpenAPI operation: %v, %v", route, err)
			}
			input := &openapi3filter.RequestValidationInput{Request: r, PathParams: params, Route: route}
			ctx := t.Context()
			if err := openapi3filter.ValidateRequest(ctx, input); (err == nil) != tc.valid {
				t.Fatalf("request schema validation = %v, want valid=%t", err, tc.valid)
			}

			w := serve(handler, r)
			wantStatus := http.StatusBadRequest
			if tc.valid {
				wantStatus = http.StatusAccepted
			}
			assertContractResponse(t, input, w, wantStatus)
		})
	}
}

func loadContract(t *testing.T) (*openapi3.T, routers.Router) {
	t.Helper()
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Validate(t.Context()); err != nil {
		t.Fatalf("invalid OpenAPI document: %v", err)
	}
	router, err := legacy.NewRouter(doc)
	if err != nil {
		t.Fatal(err)
	}

	return doc, router
}

func TestContractNotifications(t *testing.T) {
	doc, router := loadContract(t)
	id := "47ca4493-e3f9-4df3-bd71-d07e600c58c5"
	batchID := "5765d512-ae12-4d83-8a92-ed2553e93e21"
	created := time.Date(2026, time.April, 15, 12, 0, 0, 0, time.UTC)
	providerID := "provider-001"
	delivered := domain.Notification{
		ID: id, BatchID: &batchID, Status: domain.StatusDelivered,
		Recipient: "+905551234567", Channel: domain.ChannelSMS, Priority: domain.PriorityNormal, Content: "hello",
		AttemptCount: 1, ProviderMessageID: &providerID, CreatedAt: created, UpdatedAt: created.Add(time.Second),
	}
	cancelled := delivered
	cancelled.Status, cancelled.ProviderMessageID, cancelled.AttemptCount = domain.StatusCancelled, nil, 0
	batch := repository.BatchStatus{
		BatchID: batchID, Status: repository.BatchCompleted, Total: 1, CreatedAt: created,
		Counts: map[domain.Status]int{
			domain.StatusPending: 0, domain.StatusScheduled: 0, domain.StatusQueued: 0, domain.StatusProcessing: 0,
			domain.StatusDelivered: 1, domain.StatusRetrying: 0, domain.StatusFailed: 0, domain.StatusCancelled: 0,
		},
	}
	for _, tc := range []struct {
		name, method, path, operation string
		status                        int
		record                        domain.Notification
		err                           error
	}{
		{"notification status", http.MethodGet, singlePath + "/" + id, "getNotification", 200, delivered, nil},
		{"batch status", http.MethodGet, batchPath + "/" + batchID, "getBatchStatus", 200, delivered, nil},
		{"cancelled notification", http.MethodPost, singlePath + "/" + id + "/cancel", "cancelNotification", 200, cancelled, nil},
		{"claim conflict", http.MethodPost, singlePath + "/" + id + "/cancel", "cancelNotification", 409, delivered, repository.ErrCancelConflict},
		{"notification missing", http.MethodGet, singlePath + "/" + id, "getNotification", 404, delivered, repository.ErrNotFound},
		{"list result", http.MethodGet, singlePath + "?status=delivered&channel=sms&limit=1", "listNotifications", 200, delivered, nil},
		{"invalid list limit", http.MethodGet, singlePath + "?limit=101", "listNotifications", 400, delivered, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, doc.Servers[0].URL+tc.path, nil)
			r.Header.Set("X-Correlation-ID", "contract-trace")
			route, params, err := router.FindRoute(r)
			if err != nil || route.Operation.OperationID != tc.operation {
				t.Fatalf("unexpected OpenAPI operation: %v, %v", route, err)
			}
			input := &openapi3filter.RequestValidationInput{Request: r, PathParams: params, Route: route}
			if err := openapi3filter.ValidateRequest(t.Context(), input); (err != nil) != (tc.status == http.StatusBadRequest) {
				t.Fatalf("unexpected request schema validation for HTTP %d: %v", tc.status, err)
			}
			handler := NewHandler(Dependencies{Repository: notificationStoreStub{t: t, notification: tc.record, batch: batch, err: tc.err}})
			w := serve(handler, r)
			assertContractResponse(t, input, w, tc.status)
			if tc.name == "notification status" && !strings.Contains(w.Body.String(), `"provider_message_id":"provider-001"`) {
				t.Fatalf("delivered notification lacks the provider message ID: %s", w.Body)
			}
		})
	}
}

func assertContractResponse(t *testing.T, input *openapi3filter.RequestValidationInput, w *httptest.ResponseRecorder, wantStatus int) {
	t.Helper()
	if w.Code != wantStatus {
		t.Fatalf("HTTP response = %d %s, want %d", w.Code, w.Body, wantStatus)
	}
	response := &openapi3filter.ResponseValidationInput{RequestValidationInput: input, Status: w.Code, Header: w.Header()}
	response.SetBodyBytes(w.Body.Bytes())
	if err := openapi3filter.ValidateResponse(t.Context(), response); err != nil {
		t.Fatalf("response is outside the contract: %v", err)
	}
}

func TestContractOperations(t *testing.T) {
	doc, router := loadContract(t)
	for _, tc := range []struct {
		path, operation string
		status          int
		err             error
	}{
		{"/health", "health", http.StatusOK, nil},
		{"/health", "health", http.StatusServiceUnavailable, repository.ErrNotFound},
		{"/metrics", "metrics", http.StatusOK, nil},
	} {
		t.Run(fmt.Sprintf("%s/%d", tc.operation, tc.status), func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, doc.Servers[0].URL+tc.path, nil)
			route, params, err := router.FindRoute(r)
			if err != nil || route.Operation.OperationID != tc.operation {
				t.Fatalf("unexpected OpenAPI operation: %v, %v", route, err)
			}
			input := &openapi3filter.RequestValidationInput{Request: r, PathParams: params, Route: route}
			if err := openapi3filter.ValidateRequest(t.Context(), input); err != nil {
				t.Fatal(err)
			}
			handler := NewHandler(Dependencies{Repository: notificationStoreStub{t: t, err: tc.err}})
			assertContractResponse(t, input, serve(handler, r), tc.status)
		})
	}
}
