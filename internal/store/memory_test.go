package store

import (
	"context"
	"errors"
	"math"
	"testing"

	"UrlShortener/internal/domain"
	"UrlShortener/internal/shortcode"
)

func TestMemoryStoreCreate(t *testing.T) {
	generator := shortcode.NewIDGenerator(0)
	store := NewMemoryStore(generator)

	link, err := store.Create(
		context.Background(),
		"https://example.com",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if link.Code != "000001" {
		t.Fatalf("expected code 000001, got %s", link.Code)
	}

	if link.URL != "https://example.com" {
		t.Fatalf("expected URL https://example.com, got %s", link.URL)
	}

	if link.CreatedAt.IsZero() {
		t.Fatal("expected CreatedAt to be set")
	}
}

func TestMemoryStoreCreateIsIdempotent(t *testing.T) {
	generator := shortcode.NewIDGenerator(0)
	store := NewMemoryStore(generator)

	first, err := store.Create(
		context.Background(),
		"https://example.com",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	second, err := store.Create(
		context.Background(),
		"https://example.com",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if first.Code != second.Code {
		t.Fatalf(
			"expected same code, got %s and %s",
			first.Code,
			second.Code,
		)
	}

	if first.URL != second.URL {
		t.Fatalf(
			"expected same URL, got %s and %s",
			first.URL,
			second.URL,
		)
	}

	if !first.CreatedAt.Equal(second.CreatedAt) {
		t.Fatal("expected same CreatedAt")
	}
}

func TestMemoryStoreCreateDifferentURLs(t *testing.T) {
	generator := shortcode.NewIDGenerator(0)
	store := NewMemoryStore(generator)

	first, err := store.Create(
		context.Background(),
		"https://example.com/first",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	second, err := store.Create(
		context.Background(),
		"https://example.com/second",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if first.Code == second.Code {
		t.Fatalf(
			"expected different codes, got %s and %s",
			first.Code,
			second.Code,
		)
	}
}

func TestMemoryStoreCreateGeneratorError(t *testing.T) {
	generator := shortcode.NewIDGenerator(math.MaxInt64)
	store := NewMemoryStore(generator)

	_, err := store.Create(
		context.Background(),
		"https://example.com",
	)

	if !errors.Is(err, domain.ErrCodeOverflow) {
		t.Fatalf(
			"expected ErrCodeOverflow, got %v",
			err,
		)
	}
}

func TestMemoryStoreGetByCode(t *testing.T) {
	generator := shortcode.NewIDGenerator(0)
	store := NewMemoryStore(generator)

	created, err := store.Create(
		context.Background(),
		"https://example.com",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	found, err := store.GetByCode(
		context.Background(),
		created.Code,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if found.Code != created.Code {
		t.Fatalf(
			"expected code %s, got %s",
			created.Code,
			found.Code,
		)
	}

	if found.URL != created.URL {
		t.Fatalf(
			"expected URL %s, got %s",
			created.URL,
			found.URL,
		)
	}
}

func TestMemoryStoreGetByCodeNotFound(t *testing.T) {
	generator := shortcode.NewIDGenerator(0)
	store := NewMemoryStore(generator)

	_, err := store.GetByCode(
		context.Background(),
		"abcdef",
	)

	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf(
			"expected ErrNotFound, got %v",
			err,
		)
	}
}
