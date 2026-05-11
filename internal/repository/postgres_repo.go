package repository

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"github.com/qqlll4/URL-shortener/internal/models"
)

type PostgresRepo struct {
	db *sql.DB
}

func NewPostgresRepo(connStr string) (*PostgresRepo, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("ошибка открытия БД: %w", err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("ошибка подключения к БД: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)

	return &PostgresRepo{db: db}, nil
}

func (r *PostgresRepo) Save(url *models.URL) error {
	query := `INSERT INTO urls (code, original_url, clicks, created_at) 
			  VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(query, url.Code, url.OriginalURL, url.Clicks, url.CreatedAt)
	if err != nil {
		return fmt.Errorf("ошибка сохранения: %w", err)
	}
	return nil
}

func (r *PostgresRepo) FindByCode(code string) (*models.URL, error) {
	var url models.URL
	query := `SELECT code, original_url, clicks, created_at 
			  FROM urls WHERE code = $1`
	err := r.db.QueryRow(query, code).Scan(
		&url.Code, &url.OriginalURL, &url.Clicks, &url.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ошибка поиска: %w", err)
	}
	return &url, nil
}

func (r *PostgresRepo) FindByOriginalURL(originalURL string) (*models.URL, error) {
	var url models.URL
	query := `SELECT code, original_url, clicks, created_at 
			  FROM urls WHERE original_url = $1`
	err := r.db.QueryRow(query, originalURL).Scan(
		&url.Code, &url.OriginalURL, &url.Clicks, &url.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ошибка поиска: %w", err)
	}
	return &url, nil
}

func (r *PostgresRepo) Close() error {
	return r.db.Close()
}
