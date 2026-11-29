package domain

import "time"

type Channel string

const (
	ChannelSMS   Channel = "sms"
	ChannelEmail Channel = "email"
	ChannelPush  Channel = "push"
)

type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityNormal Priority = "normal"
	PriorityHigh   Priority = "high"
)

type Status string

const (
	StatusPending    Status = "pending"
	StatusScheduled  Status = "scheduled"
	StatusQueued     Status = "queued"
	StatusProcessing Status = "processing"
	StatusDelivered  Status = "delivered"
	StatusRetrying   Status = "retrying"
	StatusFailed     Status = "failed"
	StatusCancelled  Status = "cancelled"
)

// Notification holds the persisted notification and its delivery state.
type Notification struct {
	ID                string
	BatchID           *string
	ReplayOf          *string
	BatchPosition     *int16
	Recipient         string
	Channel           Channel
	Content           string
	Priority          Priority
	Status            Status
	CorrelationID     string
	TraceParent       string
	AttemptCount      int16
	AvailableAt       time.Time
	ScheduledAt       *time.Time
	LeaseToken        *string
	LeaseExpiresAt    *time.Time
	ProviderMessageID *string
	FailureReason     *string
	DeadLetteredAt    *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// Claim is a processing notification and its lease credentials.
type Claim struct {
	Notification Notification
	Token        string
	ExpiresAt    time.Time
}

// CreateInput is the notification content accepted for creation.
type CreateInput struct {
	Recipient   string
	Channel     Channel
	Content     string
	Priority    Priority
	ScheduledAt *time.Time
	TemplateID  string
	Variables   map[string]string
}
