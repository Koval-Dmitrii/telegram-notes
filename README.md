# 📝 Telegram Notes

Телеграм-бот для управления заметками с сервисной backend-частью.

Проект разделён на 2 микросервиса:
- **bot** — Telegram Bot API клиент;
- **service** — gRPC API + HTTP gateway.

Коммуникация между bot и service — по gRPC, хранение данных — в SQLite.

## ✨ Что внутри

- gRPC API для заметок (`Create/Get/List/Update/Delete`);
- HTTP gateway (grpc-gateway);
- Telegram-бот с командами `/start`, `/help`, `/add`, `/list`, `/get`, `/update`, `/delete`;
- миграции SQLite;
- генерация protobuf, моков и документации (Swagger)

## 🧩 Архитектура

Слои проекта:
- `internal/controller` — gRPC хендлеры;
- `internal/usecase` — бизнес-логика;
- `internal/repository` — работа с БД;
- `internal/bot` — bot handlers;
- `internal/app` — сборка и запуск приложений.

## 🚀 Быстрый старт

### 1) Поднять микросервисы в Docker

Сначала создайте `.env`:

```bash
cp .env.example .env
```

Потом откройте файл `.env` в корне проекта и вставьте токен:

```env
TELEGRAM_TOKEN=123456789:AA...
```

После этого можно поднимать **и service, и bot** одной командой:

```bash
task services-up
```

Остановить:

```bash
task services-down
```

Логи:

```bash
task services-logs
```

### 2) Локальный запуск (без Docker)

Сервис:

```bash
task service
```

Бот:

```bash
task bot
```

## Ещё команды

Запуск тестов:

```bash
task test
```

Тесты с race detector:

```bash
task test-race
```

Линтер:

```bash
task lint
```

Генерация protobuf + моков:

```bash
task generate
```

## ⚙️ Конфигурация

Основные переменные окружения:
- `GRPC_ADDR` (default `:50051`)
- `HTTP_ADDR` (default `:8081`)
- `DB_PATH` (default `notes.db`)
- `TELEGRAM_TOKEN`

Для Docker Compose:
- `TELEGRAM_TOKEN` прокидывается в bot контейнер;
- `service` доступен как `service:50051`.

## 📁 Структура

- `cmd/` — точки входа (`bot`, `service`);
- `internal/`
  - `app/` — инициализация и запуск;
  - `bot/` — Telegram-логика;
  - `controller/` — gRPC handlers;
  - `usecase/` — бизнес-правила;
  - `repository/` — SQLite;
  - `config/` — конфиг;
- `api/` — `.proto`;
- `pkg/` — сгенерированный код;
- `docs/spec/` — OpenAPI/Swagger;
- `migrations/` — SQL миграции;
- `docker-compose.yml` — окружение микросервисов;
- `Taskfile.yml` — единая точка запуска и automation.
