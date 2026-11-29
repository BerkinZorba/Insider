package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/repository"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/jackc/pgx/v5"
)

const templatePath = "/templates"
const welcomeTemplate = `{"name":"welcome","channel":"sms","body":"Hello {{name}} / {{name}}"}`

func TestTemplateAcceptanceFreezesContent(t *testing.T) {
	repo, dsn := openNotificationTestDatabase(t)
	handler := NewHandler(Dependencies{Repository: repo})
	post := func(path, body, key string) *httptest.ResponseRecorder {
		r := createRequest(path, body)
		if key != "" {
			r.Header.Set("Idempotency-Key", key)
		}
		return serve(handler, r)
	}
	assertAPIError(t, post(templatePath, strings.Replace(welcomeTemplate, "{{name}}", "{{bad name}}", 1), ""), 400, "invalid_request", "body")
	w := post(templatePath, welcomeTemplate, "")
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); w.Code != http.StatusCreated || err != nil || created.ID == "" {
		t.Fatalf("template creation returned %d %s (%v)", w.Code, w.Body, err)
	}
	assertAPIError(t, post(templatePath, welcomeTemplate, ""), 409, "template_name_conflict", "name")

	templated := func(id, properties string) string {
		return fmt.Sprintf(`{"recipient":"+12025550123","channel":"sms","priority":"normal","template_id":%q%s}`, id, properties)
	}
	assertAPIError(t, post(singlePath, templated(created.ID, `,"variables":{}`), ""), 400, "invalid_request", "variables")
	assertAPIError(t, post(singlePath, templated(created.ID, `,"variables":{"name":"a","name":"b"}`), ""), 400, "invalid_request", "variables")
	assertAPIError(t, post(singlePath, templated(created.ID, `,"content":""`), ""), 400, "invalid_request", "content")
	assertAPIError(t, post(singlePath, templated(unknownNotificationID, `,"variables":{"name":"Ada"}`), ""), 400, "invalid_request", "template_id")
	wrongChannel := strings.NewReplacer(`"channel":"sms"`, `"channel":"push"`, `"+12025550123"`, `"device-token"`).Replace(templated(created.ID, `,"variables":{"name":"Ada"}`))
	assertAPIError(t, post(singlePath, wrongChannel, ""), 400, "invalid_request", "template_id")

	batch := `{"notifications":[` + validSMS + `,` + templated(created.ID, `,"variables":{"name":"`+strings.Repeat("界", 81)+`"}`) + `]}`
	assertAPIError(t, post(batchPath, batch, "template-batch"), 400, "invalid_request", "notifications[1].content")
	conn, err := pgx.Connect(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conn.Close(context.Background()); err != nil {
			t.Error(err)
		}
	})
	var count int
	if err := conn.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM notifications) +
		(SELECT count(*) FROM notification_batches) + (SELECT count(*) FROM idempotency_keys)`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rejected requests left %d rows, %v", count, err)
	}

	valid := templated(created.ID, `,"variables":{"name":"{{actor}}","actor":"Ada"}`)
	first := post(singlePath, valid, "template-single")
	var accepted repository.AcceptedNotification
	if err := json.Unmarshal(first.Body.Bytes(), &accepted); first.Code != http.StatusAccepted || err != nil {
		t.Fatalf("templated notification returned %d %s (%v)", first.Code, first.Body, err)
	}
	w = post(batchPath, `{"notifications":[`+validSMS+`,`+valid+`]}`, "template-batch")
	var acceptedBatch repository.AcceptedBatch
	if err := json.Unmarshal(w.Body.Bytes(), &acceptedBatch); w.Code != http.StatusAccepted || err != nil || len(acceptedBatch.NotificationIDs) != 2 {
		t.Fatalf("mixed batch returned %d %s (%v)", w.Code, w.Body, err)
	}

	if _, err := conn.Exec(t.Context(), `UPDATE templates SET body = 'Edited {{missing}}' WHERE id = $1`, created.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{accepted.ID, acceptedBatch.NotificationIDs[1]} {
		n := readOK[notificationResponse](t, serve(handler, httptest.NewRequest(http.MethodGet, singlePath+"/"+id, nil)))
		if n.Content != "Hello {{actor}} / {{actor}}" || n.Status != domain.StatusPending {
			t.Fatalf("stored notification = %+v", n)
		}
	}
	reordered := templated(created.ID, `,"variables":{"actor":"Ada","name":"{{actor}}"}`)
	if replay := post(singlePath, reordered, "template-single"); replay.Code != http.StatusAccepted || replay.Body.String() != first.Body.String() {
		t.Fatalf("replay rerendered the template: %d %s", replay.Code, replay.Body)
	}
	assertAPIError(t, post(singlePath, strings.Replace(valid, "Ada", "Grace", 1), "template-single"), 409, "idempotency_conflict", "")
}

func TestContractTemplates(t *testing.T) {
	doc, router := loadContract(t)
	for _, tc := range []struct {
		path, body, operation string
		valid                 bool
	}{
		{templatePath, welcomeTemplate, "createTemplate", true},
		{singlePath, `{"recipient":"+12025550123","channel":"sms","priority":"normal","template_id":"` + unknownNotificationID + `","variables":{"name":"Ada"}}`, "createNotification", true},
		{singlePath, strings.TrimSuffix(validSMS, "}") + `,"template_id":"` + unknownNotificationID + `"}`, "createNotification", false},
		{singlePath, strings.TrimSuffix(validSMS, "}") + `,"variables":{}}`, "createNotification", false},
	} {
		r := createRequest(doc.Servers[0].URL+tc.path, tc.body)
		route, params, err := router.FindRoute(r)
		if err != nil || route.Operation.OperationID != tc.operation {
			t.Fatalf("operation for %s = %v (%v), want %s", tc.path, route, err, tc.operation)
		}
		input := &openapi3filter.RequestValidationInput{Request: r, PathParams: params, Route: route}
		if err := openapi3filter.ValidateRequest(t.Context(), input); (err == nil) != tc.valid {
			t.Fatalf("request %s %s validity = %v, want valid=%t", tc.path, tc.body, err, tc.valid)
		}
	}
}
