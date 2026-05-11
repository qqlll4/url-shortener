package repository

import "github.com/qqlll4/URL-shortener/internal/models"

type URLRepository interface {
	Save(url *models.URL) error
	FindByCode(code string) (*models.URL, error)
	FindByOriginalURL(originalURL string) (*models.URL, error)
}
