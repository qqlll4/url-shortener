package models

import (
	"time"
)

type URL struct {
	Code        string
	OriginalURL string
	Clicks      int
	CreatedAt   time.Time
}

type ShortenReq struct {
	URL string `json:"url"`
}

type ShortenResp struct {
	ShortURL    string `json:"short_url"`
	OriginalUrl string `json:"original_url"`
}

type Stats struct {
	ShortCode   string    `json:"short_code"`
	OriginalURL string    `json:"original_url"`
	Clicks      int       `json:"clicks"`
	CreatedAt   time.Time `json:"created_at"`
}
