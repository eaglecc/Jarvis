package domain

import "testing"

func TestNormalizeExternalURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "https",
			input: " https://example.com/docs?q=1 ",
			want:  "https://example.com/docs?q=1",
		},
		{
			name:  "loopback http",
			input: "http://127.0.0.1:8080/help",
			want:  "http://127.0.0.1:8080/help",
		},
		{
			name:    "javascript",
			input:   "javascript:alert(1)",
			wantErr: true,
		},
		{
			name:    "file",
			input:   "file:///C:/Windows/System32/calc.exe",
			wantErr: true,
		},
		{
			name:    "relative",
			input:   "/relative/path",
			wantErr: true,
		},
		{
			name:    "user information",
			input:   "https://user:password@example.com/",
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := NormalizeExternalURL(test.input)
			if test.wantErr {
				if err == nil {
					t.Fatalf("NormalizeExternalURL() error = nil, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeExternalURL() error = %v", err)
			}
			if got != test.want {
				t.Fatalf("NormalizeExternalURL() = %q, want %q", got, test.want)
			}
		})
	}
}
