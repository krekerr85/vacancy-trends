.PHONY: help up down logs dev-api dev-web test lint go-lint web-lint migrate-up migrate-down docker-build ingest

help:
	@echo "Targets: up, down, logs, dev-api, dev-web, test, lint, migrate-up, migrate-down, docker-build, ingest"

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
ingest:
	go run ./cmd/fetcher -today
	go run ./cmd/aggregator

go-lint:
	golangci-lint run ./...

web-lint:
	cd web && npm run lint

lint: go-lint web-lint

migrate-up:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir migrations postgres "$${DATABASE_URL}" up

migrate-down:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir migrations postgres "$${DATABASE_URL}" down

docker-build:
	docker build -f docker/Dockerfile.api -t hhru-parser-api:latest .
	docker build -f docker/Dockerfile.fetcher -t hhru-parser-fetcher:latest .
	docker build -f docker/Dockerfile.detailer -t hhru-parser-detailer:latest .
	docker build -f docker/Dockerfile.aggregator -t hhru-parser-aggregator:latest .
	docker build -f docker/Dockerfile.web -t hhru-parser-web:latest .
