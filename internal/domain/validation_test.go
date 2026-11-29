package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestValidation(t *testing.T) {
	for _, tc := range []struct {
		channel   Channel
		recipient string
		max       int
	}{
		{ChannelSMS, "+12", 160},
		{ChannelEmail, "name+tag@example.com", 10000},
		{ChannelPush, strings.Repeat("界", 512), 200},
	} {
		t.Run(string(tc.channel), func(t *testing.T) {
			input := CreateInput{Recipient: tc.recipient, Channel: tc.channel, Content: strings.Repeat("🙂", tc.max), Priority: PriorityHigh}
			if err := ValidateCreate(input); err != nil {
				t.Fatalf("at the Unicode character limit: %v", err)
			}
			input.Content += "🙂"
			assertInvalidCreate(t, input, "content")
		})
	}
}

func TestValidationRejectsInvalidFields(t *testing.T) {
	for _, tc := range []struct {
		name, field, value string
		channel            Channel
	}{
		{"missing channel", "channel", "", ChannelSMS},
		{"unsupported channel", "channel", "fax", ChannelSMS},
		{"missing priority", "priority", "", ChannelSMS},
		{"unsupported priority", "priority", "urgent", ChannelSMS},
		{"missing content", "content", "", ChannelSMS},
		{"blank Unicode content", "content", " \t\u2003", ChannelSMS},
		{"NUL content", "content", "hi\x00", ChannelSMS},
		{"invalid UTF-8 content", "content", "hi\xff", ChannelSMS},
		{"missing recipient", "recipient", "", ChannelPush},
		{"NUL recipient", "recipient", "token\x00", ChannelPush},
		{"invalid UTF-8 recipient", "recipient", "token\xff", ChannelPush},
		{"recipient length", "recipient", strings.Repeat("界", 513), ChannelPush},
		{"leading recipient whitespace", "recipient", " +12", ChannelSMS},
		{"trailing recipient whitespace", "recipient", "+12\u2003", ChannelSMS},
		{"SMS no plus", "recipient", "123", ChannelSMS},
		{"SMS starts with zero", "recipient", "+012", ChannelSMS},
		{"SMS too short", "recipient", "+1", ChannelSMS},
		{"SMS too long", "recipient", "+1234567890123456", ChannelSMS},
		{"email display name", "recipient", "Name <name@example.com>", ChannelEmail},
		{"email comment", "recipient", "name(comment)@example.com", ChannelEmail},
		{"email invalid dots", "recipient", "name..last@example.com", ChannelEmail},
		{"email without domain", "recipient", "name@", ChannelEmail},
		{"email too long", "recipient", strings.Repeat("a", 243) + "@example.com", ChannelEmail},
		{"push whitespace", "recipient", "a\u2003b", ChannelPush},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := CreateInput{Recipient: "+12", Channel: tc.channel, Content: "hello", Priority: PriorityNormal}
			switch tc.field {
			case "channel":
				input.Channel = Channel(tc.value)
			case "priority":
				input.Priority = Priority(tc.value)
			case "content":
				input.Content = tc.value
			case "recipient":
				input.Recipient = tc.value
			}
			assertInvalidCreate(t, input, tc.field)
		})
	}
}

func TestValidationAcceptsRecipientBoundaries(t *testing.T) {
	for _, input := range []CreateInput{
		{Recipient: "+123456789012345", Channel: ChannelSMS, Content: " hello ", Priority: PriorityLow},
		{Recipient: strings.Repeat("a", 64) + "@" + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 61), Channel: ChannelEmail, Content: "hello", Priority: PriorityNormal},
		{Recipient: "token+/:=", Channel: ChannelPush, Content: "hello", Priority: PriorityHigh},
	} {
		if err := ValidateCreate(input); err != nil {
			t.Errorf("%s at the recipient boundary: %v", input.Channel, err)
		}
	}
}

func assertInvalidCreate(t *testing.T, input CreateInput, field string) {
	t.Helper()
	err := ValidateCreate(input)
	var invalid *ValidationError
	if !errors.As(err, &invalid) || invalid.Field != field {
		t.Fatalf("validation error = %v, want field %q", err, field)
	}
}
