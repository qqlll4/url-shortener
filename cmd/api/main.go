package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/qqlll4/URL-shortener/internal/handlers"
	"github.com/qqlll4/URL-shortener/internal/middleware"
	"github.com/qqlll4/URL-shortener/internal/repository"
	"github.com/qqlll4/URL-shortener/internal/service"
)

func main() {
	port := getEnv("PORT", "8080")
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "urlshortener")

	connStr := fmt.Sprintf(
		"user=%s password=%s host=%s port=%s dbname=%s sslmode=disable",
		dbUser, dbPassword, dbHost, dbPort, dbName,
	)

	log.Printf("Подключение к БД: host=%s port=%s dbname=%s", dbHost, dbPort, dbName)

	repo, err := repository.NewPostgresRepo(connStr)
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer repo.Close()

	urlService := service.NewService(repo)
	handler := handlers.NewHandler(urlService)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/shorten", handler.CreateShortURL)
	mux.HandleFunc("/{code}", handler.Redirect)
	mux.HandleFunc("/api/stats/", handler.GetStats)

	loggedMux := middleware.LoggingMiddleware(mux)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      loggedMux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("Server starting on :%s", port)
		err := srv.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка запуска сервера: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	log.Println("Получен сигнал завершения...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Println("Завершаем текущие запросы...")
	err = srv.Shutdown(ctx)
	if err != nil {
		log.Fatalf("Ошибка при завершении сервера: %v", err)
	}

	log.Println("Все соединения закрыты. Сервер остановлен.")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
