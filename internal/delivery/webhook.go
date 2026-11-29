package delivery

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/observability"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// AttemptTimeout is the maximum time for an attempt, including rate admission.
const AttemptTimeout = domain.AttemptTimeout

const maxAcceptanceBytes = 64 << 10
const maxResponseHeaderBytes = 1 << 20

type Outcome = domain.AttemptOutcome

const (
	OutcomeAccepted  = domain.OutcomeAccepted
	OutcomeTransient = domain.OutcomeTransient
	OutcomePermanent = domain.OutcomePermanent
	OutcomeUnknown   = domain.OutcomeUnknown
)

type Result = domain.AttemptResult

// Webhook sends notifications to a configured provider endpoint.
type Webhook struct {
	endpoint  string
	address   string
	tlsConfig *tls.Config
}

// NewWebhook validates an absolute HTTP(S) endpoint.
func NewWebhook(endpoint string) (*Webhook, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, errors.New("invalid webhook endpoint, expected an absolute HTTP(S) URL")
	}

	port := parsed.Port()
	var tlsConfig *tls.Config
	if parsed.Scheme == "https" {
		tlsConfig = &tls.Config{ServerName: parsed.Hostname(), MinVersion: tls.VersionTLS12}
		if port == "" {
			port = "443"
		}
	} else if port == "" {
		port = "80"
	}
	return &Webhook{
		endpoint: parsed.String(), address: net.JoinHostPort(parsed.Hostname(), port), tlsConfig: tlsConfig,
	}, nil
}

var errWriteUnconfirmed = errors.New("webhook request write was not confirmed")

// Send performs one POST. onWritten runs once at the write result or on exit
// with an error when the transport could not confirm the write.
func (w *Webhook) Send(ctx context.Context, n domain.Notification, onWritten func(error)) (result Result) {
	ctx, span := observability.Tracer().Start(ctx, "webhook.send", trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(attribute.String("http.request.method", http.MethodPost)))
	defer func() {
		span.SetAttributes(attribute.String("delivery.outcome", string(result.Outcome)))
		if result.HTTPStatus != 0 {
			span.SetAttributes(attribute.Int("http.response.status_code", result.HTTPStatus))
		}
		if result.Outcome != OutcomeAccepted {
			span.SetStatus(codes.Error, "")
		}
		span.End()
	}()

	ctx, cancel := context.WithTimeout(ctx, AttemptTimeout)
	defer cancel()

	finish := func(err error) {
		if onWritten != nil {
			callback := onWritten
			onWritten = nil
			callback(err)
		}
	}
	defer finish(errWriteUnconfirmed)
	notSent := func(err error) Result {
		finish(err)
		return Result{Outcome: OutcomeTransient, ErrorCode: "request_not_sent"}
	}
	if err := ctx.Err(); err != nil {
		return notSent(err)
	}

	payload := struct {
		To      string         `json:"to"`
		Channel domain.Channel `json:"channel"`
		Content string         `json:"content"`
	}{To: n.Recipient, Channel: n.Channel, Content: n.Content}
	body, err := json.Marshal(payload)
	if err != nil {
		finish(err)
		return Result{Outcome: OutcomePermanent, ErrorCode: "invalid_request"}
	}

	trace := &httptrace.ClientTrace{
		WroteRequest: func(info httptrace.WroteRequestInfo) {
			finish(info.Err)
		},
	}
	req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), http.MethodPost, w.endpoint, bytes.NewReader(body))
	if err != nil {
		finish(err)
		return Result{Outcome: OutcomePermanent, ErrorCode: "invalid_request"}
	}
	req.Header.Set("Content-Type", "application/json")
	if parent := observability.TraceParent(ctx); parent != "" {
		req.Header.Set("traceparent", parent)
	}
	req.Close = true

	conn, err := w.connect(ctx)
	if err != nil {
		return notSent(err)
	}
	var response *http.Response
	defer func() {
		_ = conn.Close()
		if response != nil {
			_ = response.Body.Close()
		}
	}()
	stop := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Now()) })
	defer stop()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return notSent(err)
	}
	if err := ctx.Err(); err != nil {
		return notSent(err)
	}

	// Request.Write owns and flushes its buffer when writing to the socket.
	// Transport can invoke WroteRequest before flushing its outer buffer.
	if err := req.Write(conn); err != nil {
		finish(err)
		return Result{Outcome: OutcomeUnknown, ErrorCode: "delivery_unknown"}
	}
	finish(nil)

	headers := &io.LimitedReader{R: conn, N: maxResponseHeaderBytes}
	response, err = readFinalResponse(bufio.NewReader(headers), req)
	if err != nil {
		return Result{Outcome: OutcomeUnknown, ErrorCode: "delivery_unknown"}
	}
	headers.N = math.MaxInt64
	return responseResult(response)
}

func (w *Webhook) connect(ctx context.Context) (net.Conn, error) {
	if w.tlsConfig != nil {
		dialer := tls.Dialer{Config: w.tlsConfig}
		return dialer.DialContext(ctx, "tcp", w.address)
	}
	var dialer net.Dialer
	return dialer.DialContext(ctx, "tcp", w.address)
}

func readFinalResponse(reader *bufio.Reader, req *http.Request) (*http.Response, error) {
	for {
		resp, err := http.ReadResponse(reader, req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode < 100 || resp.StatusCode > 599 {
			return nil, errors.New("invalid webhook response status")
		}
		if resp.StatusCode >= 200 || resp.StatusCode == http.StatusSwitchingProtocols {
			return resp, nil
		}
		_ = resp.Body.Close()
	}
}

func responseResult(resp *http.Response) Result {
	status := resp.StatusCode
	switch {
	case status == http.StatusAccepted:
		id, ok := acceptanceID(resp.Body)
		if !ok {
			return Result{Outcome: OutcomeUnknown, HTTPStatus: status, ErrorCode: "invalid_acceptance"}
		}
		return Result{Outcome: OutcomeAccepted, HTTPStatus: status, ProviderMessageID: id}
	case status == http.StatusTooManyRequests || status == http.StatusServiceUnavailable:
		return Result{Outcome: OutcomeTransient, HTTPStatus: status, ErrorCode: "provider_retryable", RetryAfter: resp.Header.Get("Retry-After")}
	case status == http.StatusRequestTimeout || (status >= 500 && status <= 599):
		return Result{Outcome: OutcomeTransient, HTTPStatus: status, ErrorCode: "provider_retryable"}
	default:
		return Result{Outcome: OutcomePermanent, HTTPStatus: status, ErrorCode: "provider_rejected"}
	}
}

func acceptanceID(body io.Reader) (string, bool) {
	var response struct {
		MessageID string `json:"messageId"`
		Status    string `json:"status"`
		Timestamp string `json:"timestamp"`
	}
	data, err := io.ReadAll(io.LimitReader(body, maxAcceptanceBytes+1))
	if err != nil || len(data) > maxAcceptanceBytes || json.Unmarshal(data, &response) != nil {
		return "", false
	}
	if _, err := time.Parse(time.RFC3339, response.Timestamp); err != nil {
		return "", false
	}
	return response.MessageID, strings.TrimSpace(response.MessageID) != "" && response.Status == "accepted"
}
