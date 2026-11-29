package queue_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BerkinZorba/Insider/internal/delivery"
	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/repository"
	"github.com/BerkinZorba/Insider/internal/testsupport"
)

var burstChannels = []domain.Channel{domain.ChannelSMS, domain.ChannelEmail, domain.ChannelPush}

func TestBurstDispatch(t *testing.T) {
	runBurst(t, testsupport.StartPostgres(t), 120, true, nil)
}

func BenchmarkBurstDispatch(b *testing.B) {
	b.StopTimer()
	server := testsupport.StartPostgres(b)
	for range b.N {
		runBurst(b, server, 1000, false, b)
	}
}

type burstChannelTrace struct {
	starts, written, received []time.Time
	active, peak              int
}

type burstTrace struct {
	mu       sync.Mutex
	channels map[domain.Channel]*burstChannelTrace
	seen     map[string]bool
}

type burstSender struct {
	webhook *delivery.Webhook
	trace   *burstTrace
	writes  atomic.Int32
}

func (s *burstSender) Send(ctx context.Context, n domain.Notification, onWritten func(error)) delivery.Result {
	s.trace.mu.Lock()
	channel := s.trace.channels[n.Channel]
	channel.starts = append(channel.starts, time.Now())
	s.trace.mu.Unlock()
	return s.webhook.Send(ctx, n, func(err error) {
		if err == nil {
			s.trace.mu.Lock()
			channel.written = append(channel.written, time.Now())
			s.trace.mu.Unlock()
			s.writes.Add(1)
		}
		onWritten(err)
	})
}

func runBurst(t testing.TB, database *testsupport.Postgres, perChannel int, restart bool, benchmark *testing.B) {
	t.Helper()
	repo, db := openQueueTest(t, database)
	dsn := db.Config().ConnString()
	second, err := repository.Open(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(second.Close)
	trace := &burstTrace{channels: make(map[domain.Channel]*burstChannelTrace), seen: make(map[string]bool)}
	for i, channel := range burstChannels {
		trace.channels[channel] = &burstChannelTrace{}
		if _, err := db.Exec(t.Context(), `
			INSERT INTO notifications (id, recipient, channel, content, priority, correlation_id)
			SELECT ('00000000-0000-0000-0000-' || lpad((n + $2::int)::text, 12, '0'))::uuid,
				'recipient', $1, n::text, 'normal', 'burst-test'
			FROM generate_series(1, $3::int) AS n`, channel, i*perChannel, perChannel); err != nil {
			t.Fatal(err)
		}
	}

	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Channel domain.Channel `json:"channel"`
			Content string         `json:"content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		trace.mu.Lock()
		channel, ok := trace.channels[payload.Channel]
		if !ok {
			trace.mu.Unlock()
			t.Errorf("unexpected provider channel %q", payload.Channel)
			w.WriteHeader(400)
			return
		}
		key := string(payload.Channel) + "/" + payload.Content
		if trace.seen[key] {
			t.Errorf("more than one send for %s", key)
		}
		trace.seen[key] = true
		channel.received = append(channel.received, time.Now())
		channel.active++
		channel.peak = max(channel.peak, channel.active)
		trace.mu.Unlock()
		defer func() {
			trace.mu.Lock()
			channel.active--
			trace.mu.Unlock()
		}()
		if restart {
			// Slow responses must overlap within each rate-limited lane.
			time.Sleep(35 * time.Millisecond)
		}
		writeAcceptance(w)
	}))
	t.Cleanup(provider.Close)

	webhook := webhookForTest(t, provider.URL)
	firstSender := &burstSender{webhook: webhook, trace: trace}
	secondSender := &burstSender{webhook: webhook, trace: trace}
	if benchmark != nil {
		benchmark.StartTimer()
	}
	stopFirst, firstDone := startTestWorker(t, repo, dsn, firstSender)
	stopSecond, secondDone := startTestWorker(t, second, dsn, secondSender)
	var replacement *burstSender
	var stopReplacement context.CancelFunc
	var replacementDone <-chan struct{}
	if restart {
		waitForBurst(t, 6*time.Second, func(context.Context) (bool, error) {
			return firstSender.writes.Load() > 0 && secondSender.writes.Load() > 0 &&
				firstSender.writes.Load()+secondSender.writes.Load() >= 30, nil
		})
		stopFirst()
		waitForWorker(t, firstDone)
		replacement = &burstSender{webhook: webhook, trace: trace}
		stopReplacement, replacementDone = startTestWorker(t, repo, dsn, replacement)
	}

	waitForBurst(t, 35*time.Second, func(ctx context.Context) (bool, error) {
		var delivered, failed int
		var reasons string
		err := db.QueryRow(ctx, `
			SELECT count(*) FILTER (WHERE status = 'delivered'),
				count(*) FILTER (WHERE status = 'failed'),
				COALESCE(string_agg(DISTINCT failure_reason, ','), '')
			FROM notifications`).Scan(&delivered, &failed, &reasons)
		if err == nil && failed != 0 {
			return false, fmt.Errorf("burst audit: delivered=%d, failed=%d (%s)", delivered, failed, reasons)
		}
		return delivered == len(burstChannels)*perChannel, err
	})
	if benchmark != nil {
		benchmark.StopTimer()
	}
	stopFirst()
	stopSecond()
	if replacement != nil {
		stopReplacement()
		waitForWorker(t, replacementDone)
		if replacement.writes.Load() == 0 {
			t.Error("replacement worker did not send any notifications")
		}
	}
	waitForWorker(t, firstDone)
	waitForWorker(t, secondDone)

	var accepted, unexpected int
	if err := db.QueryRow(t.Context(), `
		SELECT count(*) FILTER (WHERE outcome = 'accepted' AND http_status = 202),
			count(*) FILTER (WHERE outcome IS DISTINCT FROM 'accepted'
				AND (outcome IS DISTINCT FROM 'transient' OR error_code IS DISTINCT FROM 'request_not_sent'))
		FROM delivery_attempts`).Scan(&accepted, &unexpected); err != nil {
		t.Fatal(err)
	}
	if accepted != len(burstChannels)*perChannel || unexpected != 0 {
		t.Errorf("burst audit: accepted=%d, unexpected=%d", accepted, unexpected)
	}

	trace.mu.Lock()
	defer trace.mu.Unlock()
	if total := len(trace.seen); total != len(burstChannels)*perChannel {
		t.Errorf("distinct provider deliveries = %d, want %d", total, len(burstChannels)*perChannel)
	}
	for _, channel := range burstChannels {
		sample := trace.channels[channel]
		if restart && sample.peak < 2 {
			t.Errorf("%s had no overlapping responses", channel)
		}
		checkWindow(t, channel, "attempt starts", sample.starts, perChannel)
		maxWritten := checkWindow(t, channel, "socket writes", sample.written, perChannel)
		checkWindow(t, channel, "provider arrivals", sample.received, perChannel)
		if benchmark != nil && len(sample.received) > 1 {
			elapsed := sample.received[len(sample.received)-1].Sub(sample.received[0])
			benchmark.ReportMetric(float64(len(sample.received)-1)/elapsed.Seconds(), string(channel)+"/s")
			benchmark.ReportMetric(float64(maxWritten), string(channel)+"-max-window")
		}
	}
}

func waitForBurst(t testing.TB, timeout time.Duration, ready func(context.Context) (bool, error)) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()
	for {
		ok, err := ready(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("burst condition not met within %v", timeout)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func checkWindow(t testing.TB, channel domain.Channel, what string, points []time.Time, count int) int {
	t.Helper()
	if len(points) != count {
		t.Errorf("%s %s = %d, want %d", channel, what, len(points), count)
	}
	slices.SortFunc(points, time.Time.Compare)
	peak, left := 0, 0
	for right, point := range points {
		for point.Sub(points[left]) >= time.Second {
			left++
		}
		peak = max(peak, right-left+1)
	}
	if peak > 100 {
		t.Errorf("%s %s peaked at %d in a rolling second, want at most 100", channel, what, peak)
	}
	return peak
}
