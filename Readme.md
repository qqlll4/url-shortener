# 🔗 URL Shortener

Сервис для сокращения ссылок на Go с PostgreSQL и Docker.

## 📋 Функционал

- ✅ Создание короткой ссылки (`POST /api/shorten`)
- ✅ Редирект по короткому коду (`GET /{code}`)
- ✅ Статистика переходов (`GET /api/stats/{code}`)
- ✅ Проверка дубликатов
- ✅ Graceful shutdown
- ✅ Контейнеризация через Docker

## 🛠 Технологии

| Технология | Назначение |
|------------|------------|
| Go 1.23 | Основной язык |
| PostgreSQL 15 | База данных |
| Docker / Docker Compose | Контейнеризация |
| net/http + gorilla/mux | HTTP-сервер и маршрутизация |
| lib/pq | Драйвер PostgreSQL |

## 🚀 Быстрый старт (через Docker)

```bash
git clone https://github.com/qqlll4/url-shortener.git
cd url-shortener
docker compose up -d --build