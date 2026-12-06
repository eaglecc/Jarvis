package logging

import (
	"strings"
	"testing"
)

func TestRedact(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		secrets []string
		keep    string
	}{
		{
			name:    "bearer token",
			input:   "Authorization: Bearer sk-live-secret-12345678",
			secrets: []string{"sk-live-secret-12345678"},
			keep:    "Authorization:",
		},
		{
			name:    "json api key",
			input:   `{"apiKey":"plain-secret-value","model":"deepseek-flash"}`,
			secrets: []string{"plain-secret-value"},
			keep:    "deepseek-flash",
		},
		{
			name:    "query token",
			input:   "https://example.test/v1?access_token=query-secret&model=demo",
			secrets: []string{"query-secret"},
			keep:    "model=demo",
		},
		{
			name:    "github token",
			input:   "token ghp_abcdefgh12345678 failed",
			secrets: []string{"ghp_abcdefgh12345678"},
			keep:    "failed",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			redacted := Redact(test.input)
			for _, secret := range test.secrets {
				if strings.Contains(redacted, secret) {
					t.Fatalf("Redact() = %q, still contains %q", redacted, secret)
				}
			}
			if !strings.Contains(redacted, test.keep) {
				t.Fatalf("Redact() = %q, removed diagnostic text %q", redacted, test.keep)
			}
		})
	}
}
