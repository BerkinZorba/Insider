package domain

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var templateVariablePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,63}$`)

type templatePart struct {
	literal  string
	variable string
}

// ValidTemplateVariable reports whether a name can appear in a placeholder.
func ValidTemplateVariable(name string) bool {
	return templateVariablePattern.MatchString(name)
}

// ValidateTemplate checks the template definition before storage.
func ValidateTemplate(name string, channel Channel, body string) error {
	if !validText(name) || strings.TrimSpace(name) == "" || utf8.RuneCountInString(name) > 120 {
		return &ValidationError{"name", "must contain 1 to 120 nonblank Unicode characters without NUL"}
	}
	if channelContentLimit(channel) == 0 {
		return &ValidationError{"channel", "must be sms, email, or push"}
	}
	_, err := parseTemplate(body)
	return err
}

// RenderTemplate substitutes each placeholder once and checks the resulting
// notification content. Variable values are treated as literal text.
func RenderTemplate(channel Channel, body string, variables map[string]string) (string, error) {
	limit := channelContentLimit(channel)
	if limit == 0 {
		return "", &ValidationError{"channel", "must be sms, email, or push"}
	}
	parts, err := parseTemplate(body)
	if err != nil {
		return "", err
	}
	var rendered strings.Builder
	remaining := limit
	for _, part := range parts {
		value := part.literal
		if part.variable != "" {
			var found bool
			value, found = variables[part.variable]
			if !found {
				return "", &ValidationError{"variables", "missing value for " + part.variable}
			}
		}
		remaining -= utf8.RuneCountInString(value)
		if remaining < 0 {
			return "", contentTooLong(limit)
		}
		rendered.WriteString(value)
	}
	content := rendered.String()
	if err := validateContent(content, limit); err != nil {
		return "", err
	}
	return content, nil
}

func parseTemplate(body string) ([]templatePart, error) {
	if !validText(body) || strings.TrimSpace(body) == "" || utf8.RuneCountInString(body) > 10000 {
		return nil, &ValidationError{"body", "must contain 1 to 10000 nonblank Unicode characters without NUL"}
	}
	var parts []templatePart
	for {
		literal, tail, hasVariable := strings.Cut(body, "{{")
		if literal != "" {
			parts = append(parts, templatePart{literal: literal})
		}
		if !hasVariable {
			return parts, nil
		}
		name, rest, closed := strings.Cut(tail, "}}")
		if !closed || !ValidTemplateVariable(name) {
			return nil, &ValidationError{"body", "expected a placeholder of the form {{name}}"}
		}
		parts = append(parts, templatePart{variable: name})
		body = rest
	}
}
