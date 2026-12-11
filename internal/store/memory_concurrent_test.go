package store

import (
	"context"
	"strconv"
	"sync"
	"testing"

	"UrlShortener/internal/shortcode"
)

func TestMemoryStoreConcurrentCreate(t *testing.T) {
	generator := shortcode.NewIDGenerator(0)
	store := NewMemoryStore(generator)

	const goroutines = 100

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func(i int) {
			defer wg.Done()

			_, err := store.Create(
				context.Background(),
				"https://example.com/"+strconv.Itoa(i),
			)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		}(i)
	}

	wg.Wait()
}
