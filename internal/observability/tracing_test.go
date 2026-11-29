package observability_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BerkinZorba/Insider/internal/api"
	"github.com/BerkinZorba/Insider/internal/delivery"
	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/observability"
	"github.com/BerkinZorba/Insider/internal/queue"
	"github.com/BerkinZorba/Insider/internal/ratelimit"
	"github.com/BerkinZorba/Insider/internal/repository"
	"github.com/BerkinZorba/Insider/internal/testsupport"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
	collector "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/proto"
)

const (
	upstreamTraceParent = "00-1234567890abcdef1234567890abcdef-0123456789abcdef-01"
	replayTraceParent   = "00-abcdef1234567890abcdef1234567890-fedcba9876543210-01"
)

func TestTracingNotificationPipeline(t *testing.T) {
	recorder := installTracingRecorder(t)
	dsn := tracingDatabase(t)
	apiRepo := tracingRepository(t, dsn)
	workerRepo := tracingRepository(t, dsn)
	apiServer := httptest.NewServer(api.NewHandler(api.Dependencies{Repository: apiRepo}))
	t.Cleanup(apiServer.Close)
	type inboundHeaders struct{ traceParent, baggage, traceState string }
	providerHeaders := make(chan inboundHeaders, 1)
	provider := httptest.NewServer(observability.TraceHTTP("POST /provider", func(w http.ResponseWriter, r *http.Request) {
		providerHeaders <- inboundHeaders{r.Header.Get("traceparent"), r.Header.Get("baggage"), r.Header.Get("tracestate")}
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, `{"messageId":"private-provider-message","status":"accepted","timestamp":"2026-04-15T12:00:00Z"}`)
	}))
	t.Cleanup(provider.Close)
	ctx, stop := context.WithTimeout(t.Context(), 10*time.Second)
	defer stop()
	create := func(parent string) repository.AcceptedNotification {
		t.Helper()
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, apiServer.URL+"/notifications?private-api-query=1",
			strings.NewReader(`{"recipient":"+905551234567","channel":"sms","content":"private-content","priority":"normal"}`))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Idempotency-Key", "private-idempotency-key")
		request.Header.Set("X-Correlation-ID", "private-correlation-id")
		request.Header.Set("traceparent", parent)
		request.Header.Set("tracestate", "vendor=private-tracestate")
		request.Header.Set("baggage", "customer=private-baggage")
		response, err := apiServer.Client().Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = response.Body.Close() }()
		var result repository.AcceptedNotification
		if err := json.NewDecoder(response.Body).Decode(&result); err != nil || response.StatusCode != http.StatusAccepted || result.ID == "" {
			t.Fatalf("acceptance = %+v, %d, %v", result, response.StatusCode, err)
		}
		return result
	}
	accepted := create(upstreamTraceParent)
	if again := create(replayTraceParent); again.ID != accepted.ID {
		t.Fatalf("idempotent create changed ID: %+v", again)
	}
	apiServer.Close()
	apiRepo.Close()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	webhook, err := delivery.NewWebhook(provider.URL + "/private-provider-route?token=private-provider-token")
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.DiscardHandler)
	worker := queue.NewWorker(workerRepo, ratelimit.NewPostgres(pool), webhook, logger)
	work, cancelWorker := context.WithCancel(ctx)
	workerDone := make(chan struct{})
	var workerErr error
	go func() {
		defer close(workerDone)
		workerErr = worker.Run(work)
	}()
	t.Cleanup(func() {
		cancelWorker()
		<-workerDone
		if workerErr != nil {
			t.Error(workerErr)
		}
	})
	var headers inboundHeaders
	select {
	case headers = <-providerHeaders:
	case <-ctx.Done():
		t.Fatal("webhook provider did not receive a request")
	}
	if headers.traceParent == "" || headers.baggage != "" || headers.traceState != "" {
		t.Errorf("provider received unexpected propagation headers: %+v", headers)
	}

	tick := time.NewTicker(15 * time.Millisecond)
	defer tick.Stop()
	for {
		n, err := workerRepo.Get(ctx, accepted.ID)
		if err != nil {
			t.Fatal(err)
		}
		if n.Status == domain.StatusDelivered {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("worker did not finish delivery, status=%s", n.Status)
		case <-tick.C:
		}
	}
	cancelWorker()
	<-workerDone

	upstream := extractTestParent(upstreamTraceParent)
	snapshot := recorder.Ended()
	server := requireTracingSpan(t, snapshot, "POST /notifications", upstream.TraceID())
	enqueue := requireTracingSpan(t, snapshot, "postgres.enqueue", upstream.TraceID())
	workerSpan := requireTracingSpan(t, snapshot, "notification.deliver", upstream.TraceID())
	begin := requireTracingSpan(t, snapshot, "postgres.begin_attempt", upstream.TraceID())
	finish := requireTracingSpan(t, snapshot, "postgres.finish_attempt", upstream.TraceID())
	client := requireTracingSpan(t, snapshot, "webhook.send", upstream.TraceID())
	providerSpan := requireTracingSpan(t, snapshot, "POST /provider", upstream.TraceID())

	requireTraceParent(t, server, upstream, trace.SpanKindServer)
	requireTraceParent(t, enqueue, server.SpanContext(), trace.SpanKindClient)
	requireTraceParent(t, workerSpan, enqueue.SpanContext(), trace.SpanKindConsumer)
	requireTraceParent(t, begin, workerSpan.SpanContext(), trace.SpanKindClient)
	requireTraceParent(t, finish, workerSpan.SpanContext(), trace.SpanKindClient)
	requireTraceParent(t, client, workerSpan.SpanContext(), trace.SpanKindClient)
	requireTraceParent(t, providerSpan, client.SpanContext(), trace.SpanKindServer)
	if propagated := extractTestParent(headers.traceParent); !propagated.IsSampled() ||
		propagated.TraceID() != client.SpanContext().TraceID() || propagated.SpanID() != client.SpanContext().SpanID() {
		t.Fatalf("webhook traceparent = %q, want client span %v", headers.traceParent, client.SpanContext())
	}
	for _, span := range []sdktrace.ReadOnlySpan{enqueue, workerSpan} {
		requireTraceAttribute(t, span, attribute.String("notification.id", accepted.ID))
	}
	requireTraceAttribute(t, workerSpan, attribute.String("delivery.outcome", "accepted"))
	requireTraceAttribute(t, workerSpan, attribute.Int("notification.attempt", 1))
	requireTraceAttribute(t, client, attribute.Int("http.response.status_code", http.StatusAccepted))
	requireTraceAttribute(t, server, attribute.Int("http.response.status_code", http.StatusAccepted))
	assertTracingRedaction(t, snapshot, "+905551234567", "private-content", "private-idempotency-key",
		"private-correlation-id", "private-api-query", "private-provider-route", "private-provider-token",
		"private-provider-message", "private-baggage", "private-tracestate")
}

func TestTracingHTTPInvalidTraceparent(t *testing.T) {
	recorder := installTracingRecorder(t)
	handler := observability.TraceHTTP("POST /example/{id}", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "private-server-error", http.StatusBadGateway)
	})
	r := httptest.NewRequest(http.MethodPost, "/example/private-id?secret=private-query", nil)
	r.Header.Set("traceparent", "private-invalid-header")
	w := httptest.NewRecorder()
	handler(w, r)
	spans := recorder.Ended()
	if w.Code != http.StatusBadGateway || len(spans) != 1 || spans[0].Name() != "POST /example/{id}" ||
		spans[0].Parent().IsValid() || spans[0].Status().Code != codes.Error {
		t.Fatalf("response code %d, spans %+v", w.Code, spans)
	}
	requireTraceAttribute(t, spans[0], attribute.Int("http.response.status_code", http.StatusBadGateway))
	assertTracingRedaction(t, spans, "private-server-error", "private-id", "private-query", "private-invalid-header")
}

func TestTracingWebhookFailure(t *testing.T) {
	recorder := installTracingRecorder(t)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "private-provider-error", http.StatusBadRequest)
	}))
	t.Cleanup(provider.Close)
	webhook, err := delivery.NewWebhook(provider.URL)
	if err != nil {
		t.Fatal(err)
	}
	result := webhook.Send(t.Context(), domain.Notification{Recipient: "+905551234567", Content: "private-content"}, nil)
	spans := recorder.Ended()
	if result.Outcome != domain.OutcomePermanent || len(spans) != 1 ||
		spans[0].Name() != "webhook.send" || spans[0].Status().Code != codes.Error {
		t.Fatalf("send outcome %s, spans %+v", result.Outcome, spans)
	}
	requireTraceAttribute(t, spans[0], attribute.String("delivery.outcome", "permanent"))
	requireTraceAttribute(t, spans[0], attribute.Int("http.response.status_code", http.StatusBadRequest))
	assertTracingRedaction(t, spans, "private-provider-error", "+905551234567", "private-content", provider.URL)
}

func TestTracingOTLPExport(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		t.Run(fmt.Sprintf("enabled=%t", enabled), func(t *testing.T) {
			type export struct {
				path, contentType string
				data              []byte
			}
			exports := make(chan export, 2)
			sink := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				data, err := io.ReadAll(r.Body)
				if err != nil {
					http.Error(w, "read export", http.StatusBadRequest)
					return
				}
				exports <- export{r.URL.Path, r.Header.Get("Content-Type"), data}
				w.Header().Set("Content-Type", "application/x-protobuf")
			}))
			t.Cleanup(sink.Close)
			t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "")
			t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
			if enabled {
				t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", sink.URL+"/otel")
			} else {
				t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", sink.URL+"/v1/traces")
			}
			shutdown, err := observability.ConfigureTracing(t.Context(), "insider-test")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { otel.SetTracerProvider(noop.NewTracerProvider()) })
			_, span := otel.Tracer("test").Start(t.Context(), "exported span")
			if span.IsRecording() != enabled {
				t.Errorf("span recording = %t, want %t", span.IsRecording(), enabled)
			}
			span.End()
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			if err := shutdown(ctx); err != nil {
				t.Fatal(err)
			}
			select {
			case got := <-exports:
				if !enabled {
					t.Fatal("the no-op configuration made an OTLP request")
				}
				var request collector.ExportTraceServiceRequest
				if err := proto.Unmarshal(got.data, &request); err != nil || got.path != "/otel/v1/traces" ||
					got.contentType != "application/x-protobuf" || !strings.Contains(request.String(), "insider-test") ||
					!strings.Contains(request.String(), "exported span") {
					t.Fatalf("unexpected OTLP request to %s: %s, %v", got.path, &request, err)
				}
			default:
				if enabled {
					t.Fatal("shutdown did not export the recorded span")
				}
			}
		})
	}
}

func installTracingRecorder(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	otel.SetTracerProvider(provider)
	t.Cleanup(func() {
		otel.SetTracerProvider(noop.NewTracerProvider())
		if err := provider.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return recorder
}

func extractTestParent(header string) trace.SpanContext {
	ctx := propagation.TraceContext{}.Extract(context.Background(), propagation.MapCarrier{"traceparent": header})
	return trace.SpanContextFromContext(ctx)
}

func requireTracingSpan(t *testing.T, spans []sdktrace.ReadOnlySpan, name string, traceID trace.TraceID) sdktrace.ReadOnlySpan {
	t.Helper()
	for _, span := range spans {
		if span.Name() == name && span.SpanContext().TraceID() == traceID {
			return span
		}
	}
	var seen []string
	for _, span := range spans {
		seen = append(seen, span.Name()+":"+span.SpanContext().TraceID().String())
	}
	t.Fatalf("span %q missing in trace %s, saw %v", name, traceID, seen)
	return nil
}

func requireTraceParent(t *testing.T, span sdktrace.ReadOnlySpan, parent trace.SpanContext, kind trace.SpanKind) {
	t.Helper()
	if span.Parent().TraceID() != parent.TraceID() || span.Parent().SpanID() != parent.SpanID() || span.SpanKind() != kind {
		t.Errorf("span %q parent = %v, kind = %s, want %v and %s", span.Name(), span.Parent(), span.SpanKind(), parent, kind)
	}
}

func requireTraceAttribute(t *testing.T, span sdktrace.ReadOnlySpan, wanted attribute.KeyValue) {
	t.Helper()
	for _, item := range span.Attributes() {
		if item.Key == wanted.Key && item.Value == wanted.Value {
			return
		}
	}
	t.Errorf("span %q attributes = %v, missing %v", span.Name(), span.Attributes(), wanted)
}

func assertTracingRedaction(t *testing.T, spans []sdktrace.ReadOnlySpan, private ...string) {
	t.Helper()
	for _, span := range spans {
		data := fmt.Sprint(span.Name(), span.Attributes(), span.Status(), span.Events(), span.Links(),
			span.SpanContext().TraceState(), span.Parent().TraceState())
		for _, value := range private {
			if strings.Contains(data, value) {
				t.Errorf("span %q exposed %q", span.Name(), value)
			}
		}
	}
}

func tracingDatabase(t *testing.T) string {
	t.Helper()
	dsn := testsupport.StartPostgres(t).NewDatabase(t)
	dir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	source := url.URL{Scheme: "file", Path: dir}
	migration, err := migrate.New(source.String(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		sourceErr, databaseErr := migration.Close()
		if err := errors.Join(sourceErr, databaseErr); err != nil {
			t.Error(err)
		}
	}()
	if err := migration.Up(); err != nil {
		t.Fatal(err)
	}
	return dsn
}

func tracingRepository(t *testing.T, dsn string) *repository.Postgres {
	t.Helper()
	repo, err := repository.Open(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	return repo
}
