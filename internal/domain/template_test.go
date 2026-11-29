package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestTemplateRendering(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		variables  map[string]string
		want       string
		field      string
	}{
		{"substitutes each placeholder once", "{{name}} / {{name}}", map[string]string{"name": "{{next}}", "next": "expanded"}, "{{next}} / {{next}}", ""},
		{"requires referenced values", "Hi {{name}}", map[string]string{"other": "Ada"}, "", "variables"},
		{"rejects malformed placeholder", "Hi {{first name}}", nil, "", "body"},
		{"rejects unclosed placeholder", "Hi {{name", nil, "", "body"},
		{"validates blank output", "{{name}}", map[string]string{"name": "\t "}, "", "content"},
		{"validates NUL in output", "{{name}}", map[string]string{"name": "a\x00b"}, "", "content"},
		{"accepts the Unicode SMS limit", "{{name}}", map[string]string{"name": strings.Repeat("界", 160)}, strings.Repeat("界", 160), ""},
		{"limits expanded content", "!{{name}}", map[string]string{"name": strings.Repeat("界", 160)}, "", "content"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RenderTemplate(ChannelSMS, tc.body, tc.variables)
			if tc.field == "" {
				if err != nil || got != tc.want {
					t.Fatalf("render = %q, %v, want %q", got, err, tc.want)
				}
				return
			}
			var invalid *ValidationError
			if got != "" || !errors.As(err, &invalid) || invalid.Field != tc.field {
				t.Fatalf("render = %q, %v, want validation error on %s", got, err, tc.field)
			}
		})
	}
}
