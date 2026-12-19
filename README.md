# go-project-template

Шаблон серверного Go-приложения: `net/http`, `slog`, `cleanenv`, слои `api` → `service` → `repository`, ручной DI, graceful shutdown, Taskfile, golangci-lint, Docker и compose.

## Как начать новый проект

1. На GitHub: **Use this template → Create a new repository**.
2. `git clone` нового репозитория.
3. `task project:prepare MODULE=github.com/me/app`: заменит путь модуля, создаст `go.mod` и обновит зависимости.
4. `task setup`: установит инструменты (`bin/<имя>/<версия>/`).
5. `cp .env.example .env && task run`.

Для первичной настройки репозитория шаблона: Settings → General → **Template repository**.

## Структура

| Путь | Назначение |
|------|-----------|
| `cmd/app` | точка входа: конфиг, сигналы, `app.Run` |
| `internal/app` | `app.go` (жизненный цикл, HTTP), `di.go` (ручной DI-контейнер) |
| `internal/config` | конфиг: YAML (`CONFIG_PATH`) + env, env приоритетнее |
| `internal/middleware` | request-id, logging, recover |
| `internal/api` | транспорт; `converter` — DTO ↔ модели сервиса |
| `internal/service` | бизнес-логика; `input` — входные модели |
| `internal/repository` | хранилище; `record` — модели записей |
| `pkg/closer` | закрытие ресурсов в порядке LIFO |
| `pkg/logger` | настройка `slog` |
| `migrations` | SQL-миграции goose |

В каждом слое `deps.go` — место для интерфейсов зависимостей слоя (интерфейс объявляет потребитель).

## Задачи

`task` показывает полный список. Основные: `format`, `lint`, `test`, `test:coverage`, `vuln`, `secrets`, `check` (всё сразу), `mocks`, `migrate:*`, `docker:build`, `compose:up`, `compose:up:postgres`.

Версии инструментов лежат в переменных `*_VERSION` в начале `Taskfile.yaml`; смена версии переустанавливает инструмент.

## База данных

Драйвер в шаблон не включён: подключите нужный (`modernc.org/sqlite`, `pgx` и т.д.) в `internal/repository`. `goose` работает с обоими: `GOOSE_DRIVER` и `GOOSE_DBSTRING` задаются в `.env`. PostgreSQL в compose запускается профилем: `task compose:up:postgres`.
