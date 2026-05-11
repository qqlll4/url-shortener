package service

import (
	"errors"
	"testing"

	"github.com/qqlll4/URL-shortener/internal/models"
)

// Фейковый репозиторий
type mockRepo struct {
	storage map[string]*models.URL
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		storage: make(map[string]*models.URL),
	}
}

func (m *mockRepo) Save(url *models.URL) error {
	if _, exists := m.storage[url.Code]; exists {
		return errors.New("code already exists")
	}
	m.storage[url.Code] = url
	return nil
}

func (m *mockRepo) FindByCode(code string) (*models.URL, error) {
	url, exists := m.storage[code]
	if !exists {
		return nil, nil
	}
	return url, nil
}

func (m *mockRepo) FindByOriginalURL(originalURL string) (*models.URL, error) {
	for _, url := range m.storage {
		if url.OriginalURL == originalURL {
			return url, nil
		}
	}
	return nil, nil
}

func TestService_CreateShortURL(t *testing.T) {
	mock := newMockRepo()
	svc := NewService(mock)

	tests := []struct {
		name      string
		inputURL  string
		wantErr   bool
		wantShort string
	}{
		{
			name:      "Успешное создание валидного URL",
			inputURL:  "https://google.com",
			wantErr:   false,
			wantShort: baseUrl + "/",
		},
		{
			name:      "Некорректный URL (без http://)",
			inputURL:  "google.com",
			wantErr:   true,
			wantShort: "",
		},
		{
			name:      "Пустой URL",
			inputURL:  "",
			wantErr:   true,
			wantShort: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.CreateShortURL(tt.inputURL)

			if (err != nil) != tt.wantErr {
				t.Errorf("CreateShortURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if got == nil {
					t.Errorf("CreateShortURL() вернул nil, ожидался ответ")
					return
				}
				if len(got.ShortURL) < len(tt.wantShort) {
					t.Errorf("ShortURL = %v, должно начинаться с %v", got.ShortURL, tt.wantShort)
				}
				if got.OriginalUrl != tt.inputURL {
					t.Errorf("OriginalUrl = %v, ожидалось %v", got.OriginalUrl, tt.inputURL)
				}
			}
		})
	}
}
