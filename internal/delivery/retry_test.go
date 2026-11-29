package delivery

import (
	"math/rand"
	"net/http"
	"testing"
	"time"
)

type fixedSource int64

func (s fixedSource) Int63() int64 { return int64(s) }
func (fixedSource) Seed(int64)     {}

func TestDelayEqualJitter(t *testing.T) {
	now := time.Date(2026, 11, 29, 11, 0, 0, 0, time.UTC)
	for i, seconds := range []int{1, 2, 4, 8, 16, 30, 30, 30} {
		attempt := i + 1
		base := time.Duration(seconds) * time.Second
		for _, endpoint := range []time.Duration{base / 2, base} {
			rng := rand.New(fixedSource(endpoint - base/2))
			if got := Delay(attempt, now, "", rng); got != endpoint {
				t.Errorf("Delay(%d) = %v, want jitter endpoint %v", attempt, got, endpoint)
			}
		}
	}
	if MaxAttempts != 5 {
		t.Errorf("MaxAttempts = %d, want 5", MaxAttempts)
	}
}

func TestDelayRetryAfter(t *testing.T) {
	now := time.Date(2026, 11, 29, 11, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		name  string
		value string
		want  time.Duration
	}{
		{"delta", " 4 ", 4 * time.Second},
		{"date", now.Add(12 * time.Second).Format(http.TimeFormat), 12 * time.Second},
		{"minimum only", "1", 2 * time.Second},
		{"invalid", "3.5", 2 * time.Second},
		{"signed delta", "+10", 2 * time.Second},
		{"past", now.Add(-time.Second).Format(http.TimeFormat), 2 * time.Second},
		{"cap delta", "1800", 15 * time.Minute},
		{"cap large delta", "99999999999999999999999999999", 15 * time.Minute},
		{"cap date", now.Add(time.Hour).Format(http.TimeFormat), 15 * time.Minute},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := Delay(3, now, test.value, rand.New(fixedSource(0))); got != test.want {
				t.Errorf("Delay with Retry-After %q = %v, want %v", test.value, got, test.want)
			}
		})
	}
}
