package urlutil

import (
	"errors"
	"strings"
	"testing"

	"UrlShortener/internal/domain"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{
			name:  "valid https URL",
			input: "https://example.com",
		},
		{
			name:  "valid http URL",
			input: "http://example.com",
		},
		{
			name:    "missing scheme",
			input:   "example.com",
			wantErr: domain.ErrInvalidURL,
		},
		{
			name:    "unsupported scheme",
			input:   "ftp://example.com",
			wantErr: domain.ErrInvalidURL,
		},
		{
			name:    "empty URL",
			input:   "",
			wantErr: domain.ErrInvalidURL,
		},
		{
			name:    "missing host",
			input:   "https://",
			wantErr: domain.ErrInvalidURL,
		},
		{
			name:    "malformed URL",
			input:   "https://example.com/%zz",
			wantErr: domain.ErrInvalidURL,
		},
		{
			name:    "URL exceeds 500 bytes",
			input:   "https://example.com/" + strings.Repeat("a", 481),
			wantErr: domain.ErrURLTooLong,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Validate(tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got == "" {
				t.Fatal("expected a valid URL")
			}
		})
	}
}
func TestValidateBlockedHosts(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "localhost", input: "http://localhost"},
		{name: "localhost with port", input: "http://localhost:8080"},
		{name: "loopback IPv4", input: "http://127.0.0.1"},
		{name: "all interfaces IPv4", input: "http://0.0.0.0"},
		{name: "loopback IPv6", input: "http://[::1]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Validate(tt.input)

			if !errors.Is(err, domain.ErrInvalidURL) {
				t.Fatalf("expected ErrInvalidURL, got %v", err)
			}
		})
	}
}
