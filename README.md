# hhru-parser

Мониторинг вакансий по языкам программирования: сбор из **Habr Career**, **Remote OK**, **Arbeitnow**, **SuperJob** и **Jooble** через публичные API/RSS, хранение в **PostgreSQL**, **Redis** для дедупликации/кэша, **Prometheus/Grafana/Alertmanager**, фронт **React + TypeScript (Vite)**. Старый hh.ru API-код оставлен изолированно, но основной fetcher больше не зависит от hh.ru API.

## Сервисы

| Сервис     | Описание |
|------------|----------|
| `cmd/api`  | REST `/api/v1/*`, `/metrics`, Redis-кэш |
| `cmd/fetcher` | Поиск вакансий в Habr Career/Remote OK/Arbeitnow/SuperJob/Jooble, дедупликация и upsert в БД |
| `cmd/detailer` | Legacy worker для hh.ru очереди, не нужен для SuperJob/Jooble |
| `cmd/aggregator` | Курсы ЦБ (USD/EUR→RUB), пересчёт `daily_*` |

## Быстрый старт (Docker Compose)

1. Скопируйте [`.env.example`](.env.example) → `.env`. **Habr Career**, **Remote OK** и **Arbeitnow** работают без ключа; для **SuperJob**/**Jooble** задайте `SUPERJOB_API_KEY` и/или `JOOBLE_API_KEY`. Источник без ключа будет пропущен.
2. `make up` — Postgres, Redis, RabbitMQ, Prometheus, Grafana, Alertmanager, Adminer.
3. Миграции (из корня репозитория, bash/Git Bash):

   ```bash
   export DATABASE_URL=postgres://hhru:hhru@localhost:5433/hhru?sslmode=disable
   go run github.com/pressly/goose/v3/cmd/goose@latest -dir migrations postgres "$DATABASE_URL" up
   ```

   Миграция `00004_merge_javascript_typescript.sql` объединяет **TypeScript** с **JavaScript** (одна категория в UI и поиске). После неё перезапустите агрегатор за нужные даты: `go run ./cmd/aggregator -day YYYY-MM-DD`.

4. В отдельных терминалах (с теми же переменными из `.env`):

   ```bash
   set DATABASE_URL=postgres://hhru:hhru@localhost:5433/hhru?sslmode=disable
   set REDIS_URL=redis://localhost:6381/0
   set FETCHER_SOURCES=habr,remoteok,arbeitnow,superjob,jooble
   set SUPERJOB_API_KEY=...
   set JOOBLE_API_KEY=...
   go run ./cmd/api
   go run ./cmd/fetcher -day 2025-05-01
   go run ./cmd/fetcher -today
   go run ./cmd/aggregator -day 2025-05-02
   ```

   Флаг **`-today`** — окно **текущего UTC-дня** (удобно для частых запусков). В Helm по умолчанию CronJob fetcher: **`0 * * * *`** (каждый час) с аргументами `["-today"]`. Суточный агрегатор по-прежнему в `cronjob-aggregator` (расписание в `values.yaml`).

   **Тренды на дашборде и вкладке Compare** строятся из таблиц `daily_*` (например `daily_language_counts`). Их заполняет **`cmd/aggregator`** после того, как в БД появились вакансии. Быстрый цикл локально: `make ingest` (эквивалент `go run ./cmd/fetcher -today` и `go run ./cmd/aggregator`).

5. Фронт: `cd web && npm install && npm run dev` — прокси на API в [vite.config.ts](web/vite.config.ts).

### URL-ы (dev)

| URL | Назначение |
|-----|------------|
| http://localhost:8080 | API |
| http://localhost:5173 | Vite (web) |
| http://localhost:3000 | Grafana (`admin`/`admin` из compose) |
| http://localhost:9090 | Prometheus |
| http://localhost:9093 | Alertmanager |
| http://localhost:15673 | RabbitMQ management |

## Источники вакансий

- **Habr Career**: публичный RSS `https://career.habr.com/vacancies/rss`, ключ не нужен.
- **Remote OK**: публичный JSON `https://remoteok.com/api`, ключ не нужен. Убедитесь, что использование соответствует [условиям Remote OK](https://remoteok.com/terms).
- **Arbeitnow**: публичный Job Board API `https://www.arbeitnow.com/api/job-board-api`, ключ не нужен.
- **SuperJob**: официальный API `https://api.superjob.ru/2.0`, ключ в `SUPERJOB_API_KEY`, endpoint `/vacancies/`.
- **Jooble**: REST API `https://jooble.org/api/{key}`, ключ в `JOOBLE_API_KEY`.

`cmd/fetcher` читает `FETCHER_SOURCES` (по умолчанию в коде: `habr,remoteok,arbeitnow,superjob,jooble`), берёт языки из таблицы `languages`, нормализует внешние вакансии и сохраняет их в `vacancies` с полями `source` и `external_id`. Для этих источников очередь RabbitMQ и `cmd/detailer` не требуются.

hh.ru: прямой HTML-парсер не используется из-за ограничений robots.txt/условий сервиса; для hh оставлен только legacy API-код.

## Kubernetes / Helm

Чарт: [`deploy/helm/hhru`](deploy/helm/hhru). Пример:

```bash
helm upgrade --install hhru ./deploy/helm/hhru -n hhru --create-namespace \
  --set global.imageRegistry=ghcr.io/your-user \
  --set env.DATABASE_URL=... --set env.REDIS_URL=... --set env.RABBITMQ_URL=...
```

Секреты в проде: **Sealed Secrets** / **External Secrets** — не класть пароли в `values.yaml`.

## ArgoCD

Пример [`deploy/argo/hhru-application.yaml`](deploy/argo/hhru-application.yaml) — замените `repoURL` и `values-prod.yaml`.

## CI/CD

- [`.github/workflows/ci.yml`](.github/workflows/ci.yml): lint, тесты, интеграционные тесты (Docker), сборка и push образов в `ghcr.io/<owner>/hhru-parser-*` на `main`.
- [`.github/workflows/cd.yml`](.github/workflows/cd.yml): упаковка Helm на git-тег `v*`.

## Интеграционные тесты

```bash
RUN_INTEGRATION=1 go test -tags=integration -v ./internal/integration/...
```

На GitHub Actions они включены автоматически.

## OpenAPI

[`docs/openapi.yaml`](docs/openapi.yaml)

## Лицензия

MIT
