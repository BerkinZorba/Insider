package queue

import (
	"context"
	"errors"
	"time"

	"github.com/BerkinZorba/Insider/internal/domain"
	"github.com/BerkinZorba/Insider/internal/repository"
)

const claimPollInterval = 50 * time.Millisecond

// ClaimStore provides the worker's queue claim operation.
type ClaimStore interface {
	Claim(context.Context, domain.Channel) (domain.Claim, error)
}

// WaitForClaim polls a channel until a notification can be claimed.
func WaitForClaim(ctx context.Context, store ClaimStore, channel domain.Channel) (domain.Claim, error) {
	for {
		if err := ctx.Err(); err != nil {
			return domain.Claim{}, err
		}
		claim, err := store.Claim(ctx, channel)
		if !errors.Is(err, repository.ErrNoClaim) {
			return claim, err
		}
		select {
		case <-ctx.Done():
			return domain.Claim{}, ctx.Err()
		case <-time.After(claimPollInterval):
		}
	}
}
