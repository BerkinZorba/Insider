package domain

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var smsRecipient = regexp.MustCompile(`^\+[1-9][0-9]{1,14}$`)
var scheduledAtFormat = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d{1,9})?(Z|[+-]([01]\d|2[0-3]):[0-5]\d)$`)

// ValidationError identifies a rejected create field without exposing its value.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// ParseScheduledAt decodes the wire timestamp. Eligibility is checked when a
// new notification is accepted, so a replay can retain its original schedule.
func ParseScheduledAt(value string) (time.Time, error) {
	at, err := time.Parse(time.RFC3339Nano, value)
	if err != nil || !scheduledAtFormat.MatchString(value) || ScheduleForStorage(at).Year() > 9999 {
		return time.Time{}, &ValidationError{"scheduled_at", "must be an RFC3339 timestamp"}
	}
	return at.UTC(), nil
}

// ValidateSchedule checks a new schedule against the acceptance clock.
func ValidateSchedule(at, now time.Time) error {
	if !at.After(now) {
		return &ValidationError{"scheduled_at", "must be in the future"}
	}
	if ScheduleForStorage(at).Year() > 9999 {
		return &ValidationError{"scheduled_at", "must be an RFC3339 timestamp"}
	}
	return nil
}

// ScheduleForStorage rounds up to PostgreSQL's timestamp precision to keep
// the persisted availability threshold at or after the requested instant.
func ScheduleForStorage(at time.Time) time.Time {
	return at.UTC().Add(time.Microsecond - time.Nanosecond).Truncate(time.Microsecond)
}

// ValidateCreate checks the input as supplied, preserving its text for delivery.
func ValidateCreate(input CreateInput) error {
	limit := channelContentLimit(input.Channel)
	if limit == 0 {
		return &ValidationError{"channel", "must be sms, email, or push"}
	}

	switch input.Priority {
	case PriorityHigh, PriorityNormal, PriorityLow:
	default:
		return &ValidationError{"priority", "must be high, normal, or low"}
	}

	if !validText(input.Recipient) || input.Recipient == "" || strings.TrimSpace(input.Recipient) != input.Recipient ||
		utf8.RuneCountInString(input.Recipient) > 512 {
		return &ValidationError{"recipient", "must contain 1 to 512 Unicode characters without surrounding whitespace or NUL"}
	}
	switch input.Channel {
	case ChannelSMS:
		if !smsRecipient.MatchString(input.Recipient) {
			return &ValidationError{"recipient", "must be an E.164 phone number"}
		}
	case ChannelEmail:
		if !validEmail(input.Recipient) {
			return &ValidationError{"recipient", "must be a bare email address of at most 254 Unicode characters"}
		}
	case ChannelPush:
		if strings.IndexFunc(input.Recipient, unicode.IsSpace) >= 0 {
			return &ValidationError{"recipient", "must be a push token without whitespace"}
		}
	}

	if input.TemplateID != "" {
		if input.Content != "" {
			return &ValidationError{"content", "must be omitted with template_id"}
		}
		return nil
	}
	if input.Variables != nil {
		return &ValidationError{"variables", "requires template_id"}
	}
	return validateContent(input.Content, limit)
}

func channelContentLimit(channel Channel) int {
	switch channel {
	case ChannelSMS:
		return 160
	case ChannelEmail:
		return 10000
	case ChannelPush:
		return 200
	default:
		return 0
	}
}

func validateContent(content string, limit int) error {
	if !validText(content) || strings.TrimSpace(content) == "" {
		return &ValidationError{"content", "must be nonblank UTF-8 text without NUL"}
	}
	if utf8.RuneCountInString(content) > limit {
		return contentTooLong(limit)
	}
	return nil
}

func contentTooLong(limit int) error {
	return &ValidationError{"content", fmt.Sprintf("must contain at most %d Unicode characters", limit)}
}

func validText(s string) bool {
	return utf8.ValidString(s) && strings.IndexByte(s, 0) == -1
}

func validEmail(s string) bool {
	_, host, ok := strings.Cut(s, "@")
	if !ok || strings.ContainsAny(host, "@()") || strings.ContainsAny(s, "<>") ||
		strings.IndexFunc(s, unicode.IsSpace) >= 0 || utf8.RuneCountInString(s) > 254 {
		return false
	}
	address, err := mail.ParseAddress(s)
	return err == nil && address.Name == ""
}
