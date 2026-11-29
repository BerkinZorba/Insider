package ratelimit

import (
	"context"
	"time"
)

const refillInterval = 10 * time.Millisecond

// waitForToken retries against the authoritative clock after each wait.
// A zero wait means the caller has successfully reserved the token.
func waitForToken(ctx context.Context, reserve func(context.Context) (time.Duration, error)) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		wait, err := reserve(ctx)
		if err != nil || wait == 0 {
			return err
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}
