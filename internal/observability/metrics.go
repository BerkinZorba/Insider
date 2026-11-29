package observability

import (
	"bytes"
	"net/http"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/expfmt"
)

var channels = [...]domain.Channel{domain.ChannelSMS, domain.ChannelEmail, domain.ChannelPush}

// WriteQueueMetrics publishes one database snapshot for the API scrape target.
// Failed reads publish only the availability gauge.
func WriteQueueMetrics(w http.ResponseWriter, depth map[domain.Channel]int64, up bool) error {
	registry := prometheus.NewRegistry()
	available := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "notifications_queue_depth_up",
		Help: "Whether the API could read queue depth from PostgreSQL.",
	})
	registry.MustRegister(available)
	if up {
		available.Set(1)
		count := prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "notifications_queue_depth",
			Help: "Notifications eligible for claim by channel.",
		}, []string{"channel"})
		for _, channel := range channels {
			count.WithLabelValues(string(channel)).Set(float64(depth[channel]))
		}
		registry.MustRegister(count)
	}
	return writePrometheus(w, registry)
}

// DeliveryMetrics records durably finalized attempts on one worker target.
type DeliveryMetrics struct {
	registry  *prometheus.Registry
	attempts  *prometheus.CounterVec
	durations *prometheus.HistogramVec
}

func NewDeliveryMetrics() *DeliveryMetrics {
	m := &DeliveryMetrics{
		registry: prometheus.NewRegistry(),
		attempts: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "notifications_delivery_attempts_total",
			Help: "Durably finalized delivery attempts by channel and outcome.",
		}, []string{"channel", "outcome"}),
		durations: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "notifications_delivery_duration_seconds",
			Help: "Elapsed time spent sending durably finalized delivery attempts.",
		}, []string{"channel"}),
	}
	for _, channel := range channels {
		m.durations.WithLabelValues(string(channel))
		for _, outcome := range []domain.AttemptOutcome{
			domain.OutcomeAccepted, domain.OutcomeTransient, domain.OutcomePermanent, domain.OutcomeUnknown,
		} {
			m.attempts.WithLabelValues(string(channel), string(outcome))
		}
	}
	m.registry.MustRegister(m.attempts, m.durations)
	return m
}

func (m *DeliveryMetrics) Observe(channel domain.Channel, outcome domain.AttemptOutcome, duration time.Duration) {
	m.attempts.WithLabelValues(string(channel), string(outcome)).Inc()
	m.durations.WithLabelValues(string(channel)).Observe(duration.Seconds())
}

func (m *DeliveryMetrics) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if err := writePrometheus(w, m.registry); err != nil {
			http.Error(w, "Metrics unavailable", http.StatusServiceUnavailable)
		}
	})
}

func writePrometheus(w http.ResponseWriter, registry *prometheus.Registry) error {
	families, err := registry.Gather()
	if err != nil {
		return err
	}
	var output bytes.Buffer
	for _, family := range families {
		if _, err := expfmt.MetricFamilyToText(&output, family); err != nil {
			return err
		}
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_, _ = w.Write(output.Bytes())
	return nil
}
