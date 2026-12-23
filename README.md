# Pizzaro Auth Service

Внутренний HTTP API проверки учётных данных. Сессиями браузера управляет NextAuth.

- cmd/api — точка входа, порт 8080.
- internal/server — проверка Bearer-токена и маршруты /health, /ready.
- migrations — схема отдельной базы PostgreSQL.

Задайте DATABASE_URL и SERVICE_TOKEN в окружении. Для новой базы выполните
`psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/001_init.sql`.
Запуск — `go run ./cmd/api`. Сборка образа — `docker build -t pizzaro/auth-service:local .`.
