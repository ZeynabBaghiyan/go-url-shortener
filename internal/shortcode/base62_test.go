package shortcode

import (
	"errors"
	"testing"

	"UrlShortener/internal/domain"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		name    string
		input   int64
		want    string
		wantErr error
	}{
		{
			name:  "encode one",
			input: 1,
			want:  "000001",
		},
		{
			name:  "encode ten",
			input: 10,
			want:  "00000a",
		},
		{
			name:  "encode sixty one",
			input: 61,
			want:  "00000Z",
		},
		{
			name:  "encode sixty two",
			input: 62,
			want:  "000010",
		},
		{
			name:    "zero is invalid",
			input:   0,
			wantErr: domain.ErrCodeOverflow,
		},
		{
			name:    "negative number is invalid",
			input:   -1,
			wantErr: domain.ErrCodeOverflow,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Encode(tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestDecode(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr error
	}{
		{
			name:  "decode one",
			input: "000001",
			want:  1,
		},
		{
			name:  "decode ten",
			input: "00000a",
			want:  10,
		},
		{
			name:  "decode sixty one",
			input: "00000Z",
			want:  61,
		},
		{
			name:  "decode sixty two",
			input: "000010",
			want:  62,
		},
		{
			name:    "code too short",
			input:   "12345",
			wantErr: domain.ErrInvalidCodeLength,
		},
		{
			name:    "code too long",
			input:   "123456789",
			wantErr: domain.ErrInvalidCodeLength,
		},
		{
			name:    "invalid character",
			input:   "00000-",
			wantErr: domain.ErrInvalidCodeCharacter,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Decode(tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	ids := []int64{
		1,
		10,
		61,
		62,
		1000,
		123456,
	}

	for _, id := range ids {
		code, err := Encode(id)
		if err != nil {
			t.Fatalf("unexpected encode error: %v", err)
		}

		got, err := Decode(code)
		if err != nil {
			t.Fatalf("unexpected decode error: %v", err)
		}

		if got != id {
			t.Fatalf("expected %d, got %d", id, got)
		}
	}
}
