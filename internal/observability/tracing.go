package observability

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

const tracingShutdownLimit = 5 * time.Second

// ConfigureTracing installs the process tracer. When disabled, no collector
// client is created and W3C traceparent can still pass through the process.
func ConfigureTracing(ctx context.Context, service string) (func(context.Context) error, error) {
	endpoint := strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"))
	if endpoint == "" {
		otel.SetTracerProvider(noop.NewTracerProvider())
		return func(context.Context) error { return nil }, nil
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" ||
		parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return nil, errors.New("OTEL_EXPORTER_OTLP_ENDPOINT must be an absolute HTTP(S) base URL")
	}
	exporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpointURL(parsed.JoinPath("v1", "traces").String()),
		otlptracehttp.WithTimeout(4*time.Second),
	)
	if err != nil {
		return nil, errors.New("could not initialize the OTLP trace exporter")
	}
	provider := sdktrace.NewTracerProvider(
		sdktrace.WithResource(resource.NewSchemaless(attribute.String("service.name", service))),
		sdktrace.WithBatcher(exporter, sdktrace.WithExportTimeout(4*time.Second)),
	)
	otel.SetTracerProvider(provider)
	return provider.Shutdown, nil
}

// ShutdownTracing flushes spans after the application's in-flight work drains.
func ShutdownTracing(shutdown func(context.Context) error, logger *slog.Logger) {
	ctx, cancel := context.WithTimeout(context.Background(), tracingShutdownLimit)
	defer cancel()
	if err := shutdown(ctx); err != nil {
		logger.Warn("flush OpenTelemetry traces failed")
	}
}

func Tracer() trace.Tracer {
	return otel.Tracer("github.com/BerkinZorba/Insider")
}

// ContextWithTraceParent accepts the W3C field used by HTTP and persisted jobs.
func ContextWithTraceParent(ctx context.Context, value string) context.Context {
	if value == "" {
		return ctx
	}
	return propagation.TraceContext{}.Extract(ctx, propagation.MapCarrier{"traceparent": value})
}

// TraceParent produces only the W3C traceparent used for cross-service delivery.
func TraceParent(ctx context.Context) string {
	if !trace.SpanContextFromContext(ctx).IsValid() {
		return ""
	}
	carrier := propagation.MapCarrier{}
	propagation.TraceContext{}.Inject(ctx, carrier)
	return carrier.Get("traceparent")
}

// TraceHTTP uses a registered route name so spans carry a stable template.
func TraceHTTP(pattern string, handler http.HandlerFunc) http.HandlerFunc {
	_, route, _ := strings.Cut(pattern, " ")
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := ContextWithTraceParent(r.Context(), r.Header.Get("traceparent"))
		ctx, span := Tracer().Start(ctx, pattern, trace.WithSpanKind(trace.SpanKindServer))
		defer span.End()

		if !span.IsRecording() {
			handler(w, r.WithContext(ctx))
			return
		}

		response := &tracedHTTPResponse{ResponseWriter: w}
		handler(response, r.WithContext(ctx))
		status := response.status
		if status == 0 {
			status = http.StatusOK
		}
		span.SetAttributes(attribute.String("http.request.method", r.Method),
			attribute.String("http.route", route), attribute.Int("http.response.status_code", status))
		if status >= http.StatusInternalServerError {
			span.SetStatus(codes.Error, "")
		}
	}
}

type tracedHTTPResponse struct {
	http.ResponseWriter
	status int
}

// Unwrap preserves websocket upgrades through http.ResponseController.
func (w *tracedHTTPResponse) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *tracedHTTPResponse) WriteHeader(status int) {
	if w.status == 0 && (status >= 200 || status == http.StatusSwitchingProtocols) {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *tracedHTTPResponse) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(p)
}

func StartDBSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return Tracer().Start(ctx, name, trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(attribute.String("db.system.name", "postgresql")))
}

// EndDBSpan records the error status without exporting database error details.
func EndDBSpan(span trace.Span, err error) {
	if err != nil {
		span.SetStatus(codes.Error, "")
	}
	span.End()
}
