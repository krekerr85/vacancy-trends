# hhru-parser

Мониторинг вакансий по языкам программирования: сбор из **Habr Career**, **HeadHunter (api.hh.ru)** при OAuth, **Remote OK**, **Arbeitnow**, **SuperJob** и **Jooble** через публичные API/RSS, хранение в **PostgreSQL**, **Redis** для дедупликации/кэша, **Prometheus/Grafana/Alertmanager**, фронт **React + TypeScript (Vite)**. Отдельный legacy-поток **detailer** (очередь RabbitMQ + детализация вакансий) по-прежнему использует `hhclient`.

## Сервисы

| Сервис     | Описание |
|------------|----------|
| `cmd/api`  | REST `/api/v1/*`, `/metrics`, Redis-кэш |
| `cmd/fetcher` | Поиск вакансий в Habr Career / HeadHunter (hh) / Remote OK / Arbeitnow / SuperJob / Jooble, дедупликация и upsert в БД |
| `cmd/detailer` | Legacy worker для hh.ru очереди, не нужен для SuperJob/Jooble |
| `cmd/hhtoken` | Запрос OAuth-токена приложения (`client_credentials`) и запись `HH_ACCESS_TOKEN` в `.env` (`-write-env`) |
| `cmd/aggregator` | Курсы ЦБ (USD/EUR→RUB), пересчёт `daily_*` |
| `cmd/logpretty` | Чтение JSON-лога fetcher (`FETCHER_LOG_FILE`) в удобном виде |
| `cmd/vacancywipe` | Полная очистка `vacancies` (CASCADE: языки, навыки, снимки). Только с `-confirm`; см. **`make vacancies-wipe`**. После очистки снова запустите fetcher и при необходимости aggregator |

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

   **Архив:** вакансии с `archived=true` скрыты из основного списка; на сайте — вкладка **Archive** (`/vacancies/archive`), в API — `GET /api/v1/vacancies?archived=true`. После прохода fetcher по источнику в архив уходят позиции, которые не попали в текущую выдачу и раньше уже отмечались как виденные в поиске (`last_seen_open_fetch_at`).

   **Очистить все вакансии:** `make vacancies-wipe`, затем снова fetcher (и при необходимости aggregator). Таблицы `daily_*` не очищаются.

   Если в UI только **hh** и нет Habr/Remote OK и т.д., проверьте **`FETCHER_SOURCES`** в `.env` (см. [`.env.example`](.env.example)) и ключи **SuperJob** / **Jooble** при необходимости.

   **Логи fetcher:** по умолчанию пишется **`logs/fetcher.log`** (JSON-строки); отключить файл: `FETCHER_LOG_FILE=` (пустое значение). В stdout остаётся человекочитаемый формат. Сводка запуска: `fetcher_run_start`, после каждого источника `fetcher_source_complete`, в конце `fetcher_run_complete`. Просмотр файла: **`make logpretty`** или внешние инструменты (см. ниже). В Kubernetes в `values.yaml` задано пустое `FETCHER_LOG_FILE` — логи только в stdout (`kubectl logs`).

5. Фронт: `cd web && npm install && npm run dev` — прокси на API в [vite.config.ts](web/vite.config.ts).

### URL-ы (dev)

| URL | Назначение |
|-----|------------|
| http://localhost:8080 | API |
| http://localhost:5173/vacancies/archive | Архив (закрытые / исчезнувшие из поиска) |
| http://localhost:3000 | Grafana (`admin`/`admin` из compose) |
| http://localhost:9090 | Prometheus |
| http://localhost:9093 | Alertmanager |
| http://localhost:3100 | Loki API (логи из Promtail) |
| http://localhost:15673 | RabbitMQ management |

## Источники вакансий

- **Habr Career**: публичный RSS `https://career.habr.com/vacancies/rss`, ключ не нужен.
- **HeadHunter (hh.ru)**: официальный API `https://api.hh.ru/vacancies` (в списке источников: `hh`). Нужны **`HH_ACCESS_TOKEN`** или пара **`CLIENT_ID`/`CLIENT_SECRET`**. Поисковый текст по языку подбирается под заголовки вакансий на hh; **`FETCHER_HH_PROFESSIONAL_ROLE`** — опционально: по умолчанию **не** передаётся `professional_role=96` (иначе часть стеков даёт пустую выдачу); задайте `FETCHER_HH_PROFESSIONAL_ROLE=96`, если нужен узкий фильтр «разработчик».
- **Remote OK**: публичный JSON `https://remoteok.com/api`, ключ не нужен. Убедитесь, что использование соответствует [условиям Remote OK](https://remoteok.com/terms).
- **Arbeitnow**: публичный Job Board API `https://www.arbeitnow.com/api/job-board-api`, ключ не нужен.
- **SuperJob**: официальный API `https://api.superjob.ru/2.0`, ключ в `SUPERJOB_API_KEY`, endpoint `/vacancies/`.
- **Jooble**: REST API `https://jooble.org/api/{key}`, ключ в `JOOBLE_API_KEY`.

`cmd/fetcher` читает `FETCHER_SOURCES` (по умолчанию в коде: `habr,remoteok,arbeitnow,superjob,jooble`; при необходимости добавьте `hh` и OAuth), берёт языки из таблицы `languages`, нормализует внешние вакансии и сохраняет их в `vacancies` с полями `source` и `external_id`. Для этих источников очередь RabbitMQ и `cmd/detailer` не требуются.

### Файловые логи и просмотр

По умолчанию fetcher дописывает **JSON Lines** в **`logs/fetcher.log`** (переменная `FETCHER_LOG_FILE`). Чтобы писать только в stdout: **`FETCHER_LOG_FILE=`** (пустая строка).

| Инструмент | Назначение |
|------------|------------|
| **`make logpretty`** / `go run ./cmd/logpretty -file logs/fetcher.log` | Встроенная утилита проекта: человекочитаемые строки из JSON |
| **[lnav](https://lnav.org)** | Интерактивный просмотр, подсветка, поиск; поддерживает JSON-логи |
| **`jq`** | Разбор JSONL: например `jq -c 'select(.event=="fetcher_run_complete")' logs/fetcher.log` |
| **`less +F`** / **`Get-Content -Wait`** (PowerShell) | «Хвост» файла в консоли |
| **Grafana Loki + Promtail / Grafana Alloy** | Централизованный сбор и поиск по полям |
| **Vector, Fluent Bit** | Отправка файловых логов в SIEM / облако / Loki |

**Docker Compose: Loki + Promtail** — в [`docker-compose.dev.yml`](docker-compose.dev.yml) подняты **`loki`** (:3100) и **`promtail`**, который читает **`./logs/fetcher.log`** (запускайте fetcher на хосте с `FETCHER_LOG_FILE=logs/fetcher.log`). В Grafana (**Explore** → datasource **Loki**) запросы вида `{job="hhru-fetcher"}`, фильтры по строке: `|= "fetcher_run_complete"`. Конфиги: [`deploy/loki/loki-config.yaml`](deploy/loki/loki-config.yaml), [`deploy/promtail/promtail-config.yml`](deploy/promtail/promtail-config.yml). Datasource Loki подключается автоматически из [`deploy/grafana/provisioning`](deploy/grafana/provisioning).

hh.ru: прямой HTML-парсинг сайта не используется; вакансии подтягиваются через официальный **JSON API** (`api.hh.ru`) в источнике `hh` при OAuth. Legacy **detailer** — отдельный контур с очередью.

OAuth приложения (`client_credentials`): задайте `CLIENT_ID` и `CLIENT_SECRET` (или `HH_CLIENT_ID` / `HH_CLIENT_SECRET`), выполните `go run ./cmd/hhtoken -write-env` — в `.env` появится `HH_ACCESS_TOKEN`. Утилита `cmd/detailer` передаёт токен в заголовке `Authorization: Bearer` при запросах к `api.hh.ru` (при отсутствии токена, но с парой id/secret, токен запрашивается автоматически при первом HTTP-вызове).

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

## Ветки

`main` и `dev` — только через PR из `feature/*` или `fix/*`. Прямой push запрещён (ruleset + CI). Подробнее: [`docs/BRANCHING.md`](docs/BRANCHING.md).

## Деплой на VPS

Полный гайд: **[`docs/DEPLOY-VPS.md`](docs/DEPLOY-VPS.md)** — GitHub Actions, GHCR, `docker-compose.prod.yml`, миграции, HTTPS, backfill.

Кратко: `cp .env.prod.example .env` → `make prod-migrate` → `make prod-up` → `make smoke`.

## CI/CD

- [`.github/workflows/ci.yml`](.github/workflows/ci.yml): lint, unit/integration-тесты, валидация Compose, push образов (`api`, `fetcher`, `aggregator`, `detailer`, `scheduler`, `web`) в `ghcr.io/<owner>/hhru-parser-*` на `main`.
- [`.github/workflows/cd.yml`](.github/workflows/cd.yml): Helm-чарт в GitHub Release на git-тег `v*`.

## Интеграционные тесты

```bash
RUN_INTEGRATION=1 go test -tags=integration -v ./internal/integration/...
```

На GitHub Actions они включены автоматически.

## OpenAPI

[`docs/openapi.yaml`](docs/openapi.yaml)

## Лицензия

MIT
