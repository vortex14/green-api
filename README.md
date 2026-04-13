# green-api

Небольшой HTTP-сервис на Go, который эмулирует базовые методы Green API для демо.

## Что есть

Сервис поднимает веб-страницу и API-методы:
- `GET /` — web UI (`web/index.html`)
- `GET /health` — health-check
- `POST /api/v1/getSettings`
- `POST /api/v1/getStateInstance`
- `POST /api/v1/sendMessage`
- `POST /api/v1/sendFileByUrl`

## Требования

- Go `1.25+`
- (Опционально) Docker + Docker Compose

## Конфиг

- `APP_ADDR` — адрес прослушивания (по умолчанию `:8080`)

Пример:
```bash
export APP_ADDR=127.0.0.1:8080
```

## Быстрый локальный запуск

### Вариант 1: Go
```bash
go mod download
go run ./cmd/server
```

### Вариант 2: через Makefile
```bash
make deps
make build
APP_ADDR=127.0.0.1:8080 ./bin/green-api
```

### Вариант 3: Docker Compose
```bash
docker compose up -d --build
```

## Проверка

```bash
curl -sS http://127.0.0.1:8080/health
```

Ожидаемый ответ:
```json
{"status":"ok"}
```

## Makefile-команды

- `make build` — собрать бинарник в `bin/green-api`
- `make run` — локальный запуск после сборки
- `make health` — проверка `http://127.0.0.1:8080/health`
- `make deploy` — server-flow: `git pull` + сборка + `systemctl restart green-api` + health
- `make status` / `make logs` / `make restart` / `make stop`

## Прод (текущая схема)

- Сервис: `systemd` unit `green-api`
- Reverse proxy: `nginx`
- Публичный URL: `https://green-api.vortex.blog`

