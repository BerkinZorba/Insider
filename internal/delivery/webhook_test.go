package delivery

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
)

const acceptedJSON = `{"messageId":"provider-1","status":"accepted","timestamp":"2026-11-29T11:00:00Z"}`

var webhookNotification = domain.Notification{
	Recipient: "+905551234567", Channel: domain.ChannelSMS, Content: "Your message",
}

func TestWebhookWriteHandoffAndAcceptance(t *testing.T) {
	written := make(chan error, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]string
		want := map[string]string{"to": webhookNotification.Recipient, "channel": "sms", "content": webhookNotification.Content}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || !reflect.DeepEqual(payload, want) {
			t.Errorf("request payload = %v, err = %v, want %v", payload, err, want)
		}
		if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("request = %s with Content-Type %q", r.Method, r.Header.Get("Content-Type"))
		}
		select {
		case err := <-written:
			if err != nil {
				t.Errorf("write handoff: %v", err)
			}
		case <-time.After(time.Second):
			t.Error("write handoff did not arrive before response")
		}
		w.WriteHeader(http.StatusEarlyHints)
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, acceptedJSON)
	}))
	defer server.Close()

	webhook := openWebhook(t, server.URL)
	result := webhook.Send(t.Context(), webhookNotification, func(err error) { written <- err })
	if result.Outcome != OutcomeAccepted || result.ProviderMessageID != "provider-1" ||
		result.HTTPStatus != http.StatusAccepted || result.ErrorCode != "" {
		t.Fatalf("Send = %+v, want acceptance", result)
	}
	if len(written) != 0 {
		t.Fatal("write handoff ran more than once")
	}
}

func TestWebhookHTTPS(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil {
			t.Error("expected a TLS connection")
		}
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, acceptedJSON)
	}))
	defer server.Close()

	webhook := openWebhook(t, server.URL)
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	webhook.tlsConfig.RootCAs = roots
	if got := webhook.Send(t.Context(), webhookNotification, nil); got.Outcome != OutcomeAccepted {
		t.Fatalf("HTTPS Send = %+v, want acceptance", got)
	}
}

func TestWebhookResponseDecisions(t *testing.T) {
	for _, test := range []struct {
		name       string
		status     int
		body       string
		outcome    Outcome
		retryAfter string
	}{
		{"request timeout", 408, "", OutcomeTransient, ""},
		{"too many requests", 429, "", OutcomeTransient, "7"},
		{"server error", 500, "", OutcomeTransient, ""},
		{"unavailable", 503, "", OutcomeTransient, "7"},
		{"bad request", 400, "", OutcomePermanent, ""},
		{"unexpected success", 200, acceptedJSON, OutcomePermanent, ""},
		{"no redirect", 307, "", OutcomePermanent, ""},
		{"malformed acceptance", 202, "{", OutcomeUnknown, ""},
		{"trailing data", 202, acceptedJSON + "{}", OutcomeUnknown, ""},
		{"missing message ID", 202, `{"status":"accepted","timestamp":"2026-11-29T11:00:00Z"}`, OutcomeUnknown, ""},
		{"wrong provider status", 202, `{"messageId":"provider-1","status":"queued","timestamp":"2026-11-29T11:00:00Z"}`, OutcomeUnknown, ""},
		{"invalid timestamp", 202, `{"messageId":"provider-1","status":"accepted","timestamp":"today"}`, OutcomeUnknown, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.URL.Path == "/redirected" {
					t.Error("followed provider redirect")
					w.WriteHeader(200)
					return
				}
				w.Header().Set("Location", "/redirected")
				w.Header().Set("Retry-After", "7")
				w.WriteHeader(test.status)
				_, _ = io.WriteString(w, test.body)
			}))
			defer server.Close()

			webhook := openWebhook(t, server.URL)
			result := webhook.Send(t.Context(), webhookNotification, nil)
			if result.Outcome != test.outcome || result.HTTPStatus != test.status ||
				result.RetryAfter != test.retryAfter || result.ErrorCode == "" || result.ProviderMessageID != "" {
				t.Errorf("Send = %+v, want outcome %q status %d Retry-After %q", result, test.outcome, test.status, test.retryAfter)
			}
			if count := requests.Load(); count != 1 {
				t.Errorf("provider received %d requests, want one", count)
			}
		})
	}
}

func TestWebhookTransportFailures(t *testing.T) {
	t.Run("expired before sending", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Error("received a request after its deadline")
		}))
		defer server.Close()
		ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
		defer cancel()

		webhook := openWebhook(t, server.URL)
		var writeErr error
		result := webhook.Send(ctx, webhookNotification, func(err error) { writeErr = err })
		if result.Outcome != OutcomeTransient || !errors.Is(writeErr, context.DeadlineExceeded) {
			t.Fatalf("expired Send = %+v, callback = %v, want proved pre-send failure", result, writeErr)
		}
	})

	t.Run("connection refused", func(t *testing.T) {
		server := httptest.NewServer(http.NotFoundHandler())
		server.Close()
		result := openWebhook(t, server.URL).Send(t.Context(), webhookNotification, nil)
		if result.Outcome != OutcomeTransient || result.HTTPStatus != 0 {
			t.Fatalf("Send to a closed listener = %+v, want proved pre-send failure", result)
		}
	})

	t.Run("deadline after write", func(t *testing.T) {
		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			// Consume the body so net/http can observe the remote close.
			_, _ = io.Copy(io.Discard, r.Body)
			select {
			case <-r.Context().Done():
			case <-time.After(time.Second):
			}
		}))
		defer server.Close()

		ctx, cancel := context.WithTimeout(t.Context(), 250*time.Millisecond)
		defer cancel()
		writes := 0
		result := openWebhook(t, server.URL).Send(ctx, webhookNotification, func(err error) {
			writes++
			if err != nil {
				t.Errorf("write handoff: %v", err)
			}
		})
		if result.Outcome != OutcomeUnknown || result.HTTPStatus != 0 || writes != 1 || requests.Load() != 1 {
			t.Fatalf("timeout Send = %+v, writes = %d, requests = %d, want unknown after a single write", result, writes, requests.Load())
		}
	})

	t.Run("caller cancels after request arrives", func(t *testing.T) {
		seen := make(chan struct{})
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			close(seen)
			<-r.Context().Done()
		}))
		defer server.Close()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		result := openWebhook(t, server.URL).Send(ctx, webhookNotification, func(err error) {
			if err != nil {
				t.Errorf("write handoff: %v", err)
			}
			select {
			case <-seen:
			case <-time.After(time.Second):
				t.Error("provider did not receive request")
			}
			cancel()
		})
		if result.Outcome != OutcomeUnknown {
			t.Fatalf("cancelled Send = %+v, want unknown", result)
		}
	})

	t.Run("response lost after write", func(t *testing.T) {
		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			_, _ = io.Copy(io.Discard, r.Body)
			conn, _, err := http.NewResponseController(w).Hijack()
			if err != nil {
				t.Error(err)
				return
			}
			_ = conn.Close()
		}))
		defer server.Close()

		result := openWebhook(t, server.URL).Send(t.Context(), webhookNotification, nil)
		if result.Outcome != OutcomeUnknown || result.HTTPStatus != 0 || requests.Load() != 1 {
			t.Fatalf("Send = %+v, requests = %d, want unknown after one request", result, requests.Load())
		}
	})
}

func openWebhook(t *testing.T, endpoint string) *Webhook {
	t.Helper()
	w, err := NewWebhook(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	return w
}
