package shortcode

import (
	"math"
	"testing"

	"UrlShortener/internal/domain"
)

func TestIDGeneratorNext(t *testing.T) {
	generator := NewIDGenerator(0)
	id, err := generator.Next()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 1 {
		t.Fatalf("expected 1, got %d", id)
	}
	id, err = generator.Next()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 2 {
		t.Fatalf("expected 2, got %d", id)
	}
}

func TestIDGeneratorOverflow(t *testing.T) {
	generator := NewIDGenerator(math.MaxInt64)
	_, err := generator.Next()
	if err != domain.ErrCodeOverflow {
		t.Fatalf("expected ErrCodeOverflow, got %v", err)
	}
}
