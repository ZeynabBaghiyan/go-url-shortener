package store

import (
	"context"
	"strconv"
	"testing"

	"UrlShortener/internal/shortcode"
)

func BenchmarkMemoryStoreCreate(b *testing.B) {
	generator := shortcode.NewIDGenerator(0)
	store := NewMemoryStore(generator)

	ctx := context.Background()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := store.Create(
			ctx,
			"https://example.com/"+strconv.Itoa(i),
		)

		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMemoryStoreGetByCode(b *testing.B) {
	generator := shortcode.NewIDGenerator(0)
	store := NewMemoryStore(generator)

	ctx := context.Background()

	link, err := store.Create(
		ctx,
		"https://example.com",
	)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := store.GetByCode(ctx, link.Code)

		if err != nil {
			b.Fatal(err)
		}
	}
}
