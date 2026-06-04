.PHONY: help up down logs dev-api dev-web test lint go-lint web-lint migrate-up migrate-down docker-build ingest ingest-today backfill-month aggregate-month hh-details logpretty hhtoken vacancies-wipe prod-config prod-migrate prod-up prod-down prod-logs smoke branch-protection

branch-protection:
	sh ./scripts/setup-branch-protection.sh

help:
	@echo "Targets: up, down, logs, dev-api, dev-web, test, lint, migrate-up, migrate-down, docker-build, ingest, ingest-today, backfill-month, aggregate-month, logpretty, hhtoken, vacancies-wipe"
	@echo "  prod-config, prod-migrate, prod-up, prod-down, prod-logs, smoke — VPS production (docker-compose.prod.yml)"
	@echo "  up — infra + scheduler (hourly ingest UTC, logs/fetcher.log)"

up:
	docker compose -f docker-compose.dev.yml up -d

down:
	docker compose -f docker-compose.dev.yml down

logs:
	docker compose -f docker-compose.dev.yml logs -f

dev-api:
	go run ./cmd/api

dev-web:
	cd web && npm run dev

test:
	go test ./internal/... ./cmd/...

# Сбор вакансий за сегодня (UTC) + пересчёт daily_* для трендов на дашборде (нужны DATABASE_URL, REDIS_URL, .env)
ingest: ingest-today

ingest-today:
	go run ./cmd/fetcher -today
	go run ./cmd/aggregator

# Первичная загрузка: последние 30 UTC-дней, до 20 страниц на источник/язык (HH list-only для скорости).
# После: ingest-today каждые 6 ч (Helm fetcher.schedule) или make ingest-today.
backfill-month:
	FETCHER_MAX_PAGES=20 FETCHER_HH_SKIP_DETAIL=true go run ./cmd/fetcher -days 30
	$(MAKE) aggregate-month

aggregate-month:
	go run ./cmd/aggregator -days 30

# Fill description for hh rows already in DB (after backfill-month with FETCHER_HH_SKIP_DETAIL).
hh-details:
	go run ./cmd/hhdetails

hh-details-reformat:
	go run ./cmd/hhdetails -redo

hhtoken:
	go run ./cmd/hhtoken -write-env

# Delete all vacancy rows (CASCADE: languages, skills, snapshots). Requires DATABASE_URL. Then: fetcher + aggregator.
vacancies-wipe:
	go run ./cmd/vacancywipe -confirm

# Pretty-print JSON lines from FETCHER_LOG_FILE (default logs/fetcher.log)
logpretty:
	go run ./cmd/logpretty -file logs/fetcher.log

go-lint:
	golangci-lint run ./...

web-lint:
	cd web && npm run lint

lint: go-lint web-lint

migrate-up:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir migrations postgres "$${DATABASE_URL}" up

migrate-down:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir migrations postgres "$${DATABASE_URL}" down

prod-config:
	docker compose -f docker-compose.prod.yml config

prod-migrate:
	docker compose -f docker-compose.prod.yml --profile setup run --rm migrate

prod-up:
	docker compose -f docker-compose.prod.yml up -d

prod-down:
	docker compose -f docker-compose.prod.yml down

prod-logs:
	docker compose -f docker-compose.prod.yml logs -f

smoke:
	sh ./scripts/smoke.sh

docker-build:
	docker build -f docker/Dockerfile.api -t hhru-parser-api:latest .
	docker build -f docker/Dockerfile.fetcher -t hhru-parser-fetcher:latest .
	docker build -f docker/Dockerfile.detailer -t hhru-parser-detailer:latest .
	docker build -f docker/Dockerfile.aggregator -t hhru-parser-aggregator:latest .
	docker build -f docker/Dockerfile.scheduler -t hhru-parser-scheduler:latest .
	docker build -f docker/Dockerfile.web -t hhru-parser-web:latest .
