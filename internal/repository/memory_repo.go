package repository

import (
	"fmt"
	"github.com/qqlll4/URL-shortener/internal/models"
	"sync"
)

type Memory struct {
	urls map[string]*models.URL
	mu   sync.RWMutex
}

func NewMemory() *Memory {
	return &Memory{
		urls: make(map[string]*models.URL),
	}
}

func (s *Memory) Save(url *models.URL) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.urls[url.Code]
	if exists {
		return fmt.Errorf("code %s already exists", url.Code)
	}

	s.urls[url.Code] = url
	return nil
}

func (s *Memory) FindByCode(code string) (*models.URL, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	url, exists := s.urls[code]
	if !exists {
		return nil, fmt.Errorf("code %s is not found", code)
	}
	return url, nil
}

func (s *Memory) FindByOriginalURL(originalURL string) (*models.URL, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, url := range s.urls {
		if url.OriginalURL == originalURL {
			return url, nil
		}
	}
	return nil, fmt.Errorf("original URL %s not found", originalURL)
}
