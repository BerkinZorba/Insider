package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/legacy"
)

func TestContractCreate(t *testing.T) {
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

	handler := NewHandler(Dependencies{Repository: createStoreStub{t: t, allow: true}})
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
			if w.Code != wantStatus {
				t.Fatalf("HTTP response = %d %s, want %d", w.Code, w.Body, wantStatus)
			}
			response := &openapi3filter.ResponseValidationInput{RequestValidationInput: input, Status: w.Code, Header: w.Header()}
			response.SetBodyBytes(w.Body.Bytes())
			if err := openapi3filter.ValidateResponse(ctx, response); err != nil {
				t.Fatalf("response is outside the contract: %v", err)
			}
		})
	}
}
