package domain

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var smsRecipient = regexp.MustCompile(`^\+[1-9][0-9]{1,14}$`)

// ValidationError identifies a rejected create field without exposing its value.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// ValidateCreate checks the input as supplied, preserving its text for delivery.
func ValidateCreate(input CreateInput) error {
	var contentLimit int
	switch input.Channel {
	case ChannelSMS:
		contentLimit = 160
	case ChannelEmail:
		contentLimit = 10000
	case ChannelPush:
		contentLimit = 200
	default:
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

	if !validText(input.Content) || strings.TrimSpace(input.Content) == "" {
		return &ValidationError{"content", "must be nonblank UTF-8 text without NUL"}
	}
	if utf8.RuneCountInString(input.Content) > contentLimit {
		return &ValidationError{"content", fmt.Sprintf("must contain at most %d Unicode characters", contentLimit)}
	}
	return nil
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
