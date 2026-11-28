package domain

import "testing"

func TestTransitions(t *testing.T) {
	transitions := map[Status][]Status{
		StatusPending:    {StatusQueued, StatusCancelled},
		StatusScheduled:  {StatusQueued, StatusCancelled},
		StatusQueued:     {StatusProcessing, StatusCancelled},
		StatusProcessing: {StatusQueued, StatusDelivered, StatusRetrying, StatusFailed},
		StatusRetrying:   {StatusQueued, StatusCancelled},
		StatusDelivered:  nil,
		StatusFailed:     nil,
		StatusCancelled:  nil,
		"unrecognized":   nil,
	}

	for from, allowed := range transitions {
		for to := range transitions {
			want := false
			for _, next := range allowed {
				if to == next {
					want = true
					break
				}
			}
			t.Run(string(from)+"/"+string(to), func(t *testing.T) {
				if got := CanTransition(from, to); got != want {
					t.Errorf("CanTransition(%q, %q) = %t, want %t", from, to, got, want)
				}
			})
		}
	}
}
