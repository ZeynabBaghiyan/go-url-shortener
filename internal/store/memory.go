package store

import (
	"context"
	"sync"
	"time"

	"UrlShortener/internal/domain"
	"UrlShortener/internal/shortcode"
)

type MemoryStore struct {
	mu          sync.RWMutex
	byCode      map[string]domain.Link
	byURL       map[string]domain.Link
	idGenerator *shortcode.IDGenerator
}

func NewMemoryStore(idGenerator *shortcode.IDGenerator) *MemoryStore {
	return &MemoryStore{
		byCode:      make(map[string]domain.Link),
		byURL:       make(map[string]domain.Link),
		idGenerator: idGenerator,
	}
}

func (s *MemoryStore) Create(ctx context.Context, url string) (domain.Link, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if link, exists := s.byURL[url]; exists {
		return link, nil
	}

	id, err := s.idGenerator.Next()
	if err != nil {
		return domain.Link{}, err
	}
	code, err1 := shortcode.Encode(id)
	if err1 != nil {
		return domain.Link{}, err1
	}
	link := domain.Link{
		Code:      code,
		URL:       url,
		CreatedAt: time.Now(),
	}
	s.byCode[code] = link
	s.byURL[url] = link

	return link, nil
}

func (s *MemoryStore) GetByCode(ctx context.Context, code string) (domain.Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	link, exists := s.byCode[code]
	if !exists {
		return domain.Link{}, domain.ErrNotFound
	}
	return link, nil
}
