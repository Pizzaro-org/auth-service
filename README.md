# Pizzaro Auth Service

Внутренний HTTP API проверки учётных данных. Сессиями браузера управляет NextAuth.

- cmd/api — точка входа, порт 8080.
- internal/server — проверка Bearer-токена и маршруты /health, /ready.
- migrations — схема отдельной базы PostgreSQL.

Задайте DATABASE_URL, SERVICE_TOKEN и отдельный случайный OTP_SECRET длиной не менее 32 байт в окружении. Для новой базы выполните
`psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/001_init.sql`.
Запуск — `go run ./cmd/api`. Сборка образа — `docker build -t pizzaro/auth-service:local .`.

## Подключение сайта

internal/auth содержит обработчики входа. Все три POST принимают JSON и требуют Authorization с Bearer-токеном SERVICE_TOKEN. Используйте закрытую сеть и защищённый транспорт. Не записывайте тела запросов и ответов в журналы.

- /api/auth/admin принимает username и password, проверяет bcrypt и возвращает id и username.
- /api/auth/otp/issue принимает email в нижнем регистре. Код получает только сервер Next.js для отправки письма. В PostgreSQL хранится HMAC. Повторная отправка доступна через минуту, в том числе при ошибке почты.
- /api/auth/otp/verify принимает email и шестизначный code. При успехе возвращает 204 и погашает код. Срок действия 5 минут, до пяти попыток.

Перед включением перенесите AdminUser с исходными id и хешами bcrypt, синхронизируйте последовательность id. Старые коды не переносятся. На стороне Next.js задайте AUTH_SERVICE_URL и AUTH_SERVICE_TOKEN (значение SERVICE_TOKEN). Без URL остаётся прежний вход через Prisma. При сбое включённого сервиса локальная проверка не используется.

NextAuth сохраняет управление сессиями. Перед публичным запуском настройте ограничение частоты запросов на вход на внешнем шлюзе и очистку устаревших записей otp_codes.
