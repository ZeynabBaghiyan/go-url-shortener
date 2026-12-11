package store

import (
	"context"
	"sync"
	"testing"
)

func TestPostgresStoreConcurrentCreateSameURL(t *testing.T) {
	store := newTestPostgresStore(t)
	cleanTestDatabase(t, store)

	const numberOfRequests = 100

	ctx := context.Background()
	url := "https://example.com/concurrent"

	results := make([]string, numberOfRequests)
	errorsResult := make([]error, numberOfRequests)

	var wg sync.WaitGroup

	for i := 0; i < numberOfRequests; i++ {
		wg.Add(1)

		go func(index int) {
			defer wg.Done()

			link, err := store.Create(ctx, url)
			if err != nil {
				errorsResult[index] = err
				return
			}

			results[index] = link.Code
		}(i)
	}

	wg.Wait()

	for i := 0; i < numberOfRequests; i++ {
		if errorsResult[i] != nil {
			t.Fatalf("request %d failed: %v", i, errorsResult[i])
		}

		if results[i] != results[0] {
			t.Fatalf("expected same code, got %s and %s", results[i], results[0])
		}
	}

	var count int64

	err := store.db.Model(&linkModel{}).Where("url = ?", url).Count(&count).Error
	if err != nil {
		t.Fatalf("failed to count created links: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected exactly one link, got %d", count)
	}
}
