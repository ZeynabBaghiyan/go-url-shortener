package store

import (
	"context"
	"strconv"
	"testing"
)

func BenchmarkPostgresStoreCreate(b *testing.B) {
	store := newTestPostgresStore(b)
	cleanTestDatabase(b, store)

	ctx := context.Background()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := store.Create(ctx, "https://example.com/"+strconv.Itoa(i))
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPostgresStoreGetByCode(b *testing.B) {
	store := newTestPostgresStore(b)
	cleanTestDatabase(b, store)

	ctx := context.Background()

	link, err := store.Create(ctx, "https://example.com/benchmark")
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
