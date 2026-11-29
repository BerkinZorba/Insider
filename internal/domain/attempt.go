package domain

import "time"

const (
	// MaxAttempts includes the initial send.
	MaxAttempts = 5
	// AttemptTimeout covers both rate admission and the provider request.
	AttemptTimeout = 3 * time.Second
)

// Attempt identifies one durable send attempt under a specific lease.
type Attempt struct {
	NotificationID string
	Number         int16
	LeaseToken     string
	StartedAt      time.Time
}

// AttemptOutcome matches the delivery_attempts outcome enum.
type AttemptOutcome string

const (
	OutcomeAccepted  AttemptOutcome = "accepted"
	OutcomeTransient AttemptOutcome = "transient"
	OutcomePermanent AttemptOutcome = "permanent"
	OutcomeUnknown   AttemptOutcome = "unknown"
)

// AttemptResult carries the provider outcome and retry metadata.
type AttemptResult struct {
	Outcome           AttemptOutcome
	ProviderMessageID string
	HTTPStatus        int
	ErrorCode         string
	RetryAfter        string
}
