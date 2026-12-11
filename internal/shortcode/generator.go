package shortcode

import (
	"math"
	"sync"

	"UrlShortener/internal/domain"
)

type IDGenerator struct {
	mu      sync.Mutex
	current int64
}

func NewIDGenerator(current int64) *IDGenerator {
	return &IDGenerator{
		current: current,
	}
}

func (g *IDGenerator) Next() (int64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.current == math.MaxInt64 {
		return 0, domain.ErrCodeOverflow
	}
	g.current++
	return g.current, nil
}
