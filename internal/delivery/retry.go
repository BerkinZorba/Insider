package delivery

import (
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
)

// MaxAttempts includes the initial delivery attempt.
const MaxAttempts = domain.MaxAttempts

const (
	maxBackoff    = 30 * time.Second
	maxRetryAfter = 15 * time.Minute
)

// Delay returns equal jitter after a failed attempt, subject to the provider's
// bounded Retry-After minimum. The caller owns the RNG.
func Delay(attempt int, now time.Time, retryAfter string, rng *rand.Rand) time.Duration {
	exponent := min(max(attempt, 1), 6) - 1
	base := min(maxBackoff, time.Second<<exponent)
	half := base / 2
	jitter := half + time.Duration(rng.Int63n(int64(base-half)+1))
	return max(jitter, retryAfterDelay(now, retryAfter))
}

func retryAfterDelay(now time.Time, value string) time.Duration {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	if strings.IndexFunc(value, func(r rune) bool { return r < '0' || r > '9' }) == -1 {
		seconds, err := strconv.ParseUint(value, 10, 64)
		if err != nil || seconds >= uint64(maxRetryAfter/time.Second) {
			return maxRetryAfter
		}
		return time.Duration(seconds) * time.Second
	}
	date, err := http.ParseTime(value)
	if err != nil {
		return 0
	}
	return min(max(date.Sub(now), 0), maxRetryAfter)
}
