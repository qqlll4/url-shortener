package service

import (
	"fmt"
	"github.com/qqlll4/URL-shortener/internal/models"
	"github.com/qqlll4/URL-shortener/internal/repository"
	"github.com/qqlll4/URL-shortener/pkg/generator"
	"strings"
	"time"
)

const (
	baseUrl = "http://localhost:8080"
)

type Service struct {
	repo repository.URLRepository
}

func NewService(repo repository.URLRepository) *Service {
	return &Service{repo: repo}
}

func ValidURL(url string) bool {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return false
	}
	return true
}

func (s *Service) CreateShortURL(originalURL string) (*models.ShortenResp, error) {
	if !ValidURL(originalURL) {
		return nil, fmt.Errorf("The url %s is incorrect", originalURL)
	}

	url, _ := s.repo.FindByOriginalURL(originalURL)

	if url != nil {
		return &models.ShortenResp{
			OriginalUrl: originalURL,
			ShortURL:    baseUrl + "/" + url.Code,
		}, nil
	}

	var code string
	codeUniq := false
	for codeUniq != true {
		code = generator.GeneratingShortCode(6)
		urlEx, _ := s.repo.FindByCode(code)

		if urlEx != nil {
			continue
		}
		codeUniq = true
	}

	newUrl := &models.URL{
		OriginalURL: originalURL,
		Code:        code,
		Clicks:      0,
		CreatedAt:   time.Now(),
	}

	err := s.repo.Save(newUrl)
	if err != nil {
		return nil, err
	}

	return &models.ShortenResp{
		ShortURL:    baseUrl + "/" + newUrl.Code,
		OriginalUrl: originalURL,
	}, nil
}

func (s *Service) GetOriginalURL(code string) (string, error) {
	url, err := s.repo.FindByCode(code)
	if err != nil {
		return "", err
	}
	if url == nil {
		return "", fmt.Errorf("url with code %s not found", code)
	}
	url.Clicks++
	s.repo.Save(url)
	return url.OriginalURL, nil
}

func (s *Service) GetStats(code string) (models.Stats, error) {
	url, err := s.repo.FindByCode(code)
	if err != nil {
		return models.Stats{}, err
	}
	if url == nil {
		return models.Stats{}, fmt.Errorf("url with code %s not found", code)
	}
	return models.Stats{
		ShortCode:   url.Code,
		OriginalURL: url.OriginalURL,
		Clicks:      url.Clicks,
		CreatedAt:   url.CreatedAt,
	}, nil
}
