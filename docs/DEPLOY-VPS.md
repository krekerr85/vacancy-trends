# Деплой hhru-parser на VPS

Пошаговый гайд: GitHub Actions → образы в GHCR → один VPS с Docker Compose.

## Что получится

| Компонент | Роль |
|-----------|------|
| **postgres** | Хранение вакансий, `daily_*`, языки |
| **redis** | Дедупликация fetcher, кэш API |
| **api** | REST `/api/v1/*`, `/healthz`, `/metrics` |
| **web** | React UI (nginx) |
| **scheduler** | Cron: `fetcher -today` + `aggregator` каждые 6 ч (UTC) |
| **gateway** | Единая точка входа: `/api` → api, остальное → web |

Опционально: профиль **`tls`** — Caddy с Let's Encrypt (см. [HTTPS](#https-lets-encrypt)).

---

## 1. Требования к VPS

- **ОС**: Ubuntu 22.04/24.04 или Debian 12
- **RAM**: от 2 GB (4 GB комфортнее с Postgres + fetcher)
- **Диск**: от 20 GB SSD
- **Порты**: 80 (и 443 при TLS) открыты в firewall
- Установлены: **Docker** 24+, **Docker Compose** v2, **git**

```bash
# Ubuntu — установка Docker (официальный скрипт)
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker "$USER"
# перелогиньтесь, чтобы группа docker применилась
```

---

## 2. GitHub: CI/CD и образы

### Автотесты (каждый PR и push в `main`)

Workflow [`.github/workflows/ci.yml`](../.github/workflows/ci.yml):

1. **go** — `golangci-lint`, `go test ./internal/... ./cmd/...`
2. **web** — `npm ci`, `npm run build`, `npm run lint`
3. **integration** — Postgres в Docker (`dockertest`), `go test -tags=integration`
4. **compose** — валидация `docker-compose.prod.yml`
5. **docker** (только push в `main`) — сборка и push в **ghcr.io**:

   - `hhru-parser-api`
   - `hhru-parser-fetcher`
   - `hhru-parser-aggregator`
   - `hhru-parser-detailer`
   - `hhru-parser-web`
   - `hhru-parser-scheduler`

Теги: `latest` и `:<git-sha>`.

### Публикация пакетов GHCR

1. Репозиторий → **Settings** → **Actions** → **General** → Workflow permissions: **Read and write**.
2. **Packages** → видимость `hhru-parser-*`: Public или доступ VPS по `docker login ghcr.io`.

На VPS для приватных образов:

```bash
echo "$GITHUB_TOKEN" | docker login ghcr.io -u YOUR_GITHUB_USER --password-stdin
```

(`GITHUB_TOKEN` с правом `read:packages` или classic PAT.)

### Релиз Helm (тег `v*`)

[`.github/workflows/cd.yml`](../.github/workflows/cd.yml) — упаковка чарта `deploy/helm/hhru` при push тега `v1.2.3`. Для VPS с Compose Helm не обязателен.

### Локальные тесты (как в CI)

```bash
make test                    # или: go test ./internal/... ./cmd/...
go test -tags=integration ./internal/integration/...   # нужен Docker
cd web && npm ci && npm run build && npm run lint
docker compose -f docker-compose.prod.yml config
```

---

## 3. Подготовка VPS

```bash
sudo mkdir -p /opt/hhru-parser
sudo chown "$USER:$USER" /opt/hhru-parser
cd /opt/hhru-parser

git clone https://github.com/YOUR_USER/hhru-parser.git .
cp .env.prod.example .env
nano .env   # пароли, DOMAIN, HH OAuth, FETCHER_SOURCES
```

### Обязательные переменные в `.env`

| Переменная | Пример |
|------------|--------|
| `POSTGRES_PASSWORD` | длинный случайный пароль |
| `DATABASE_URL` | `postgres://hhru:PASSWORD@postgres:5432/hhru?sslmode=disable` |
| `IMAGE_REGISTRY` | `ghcr.io/your-github-user` (lowercase) |
| `IMAGE_TAG` | `latest` или конкретный SHA с main |
| `HH_USER_AGENT` | `hhru-parser/1.0 (you@domain.com)` — **обязательно для hh.ru** |
| `CLIENT_ID` / `CLIENT_SECRET` или `HH_ACCESS_TOKEN` | если в `FETCHER_SOURCES` есть `hh` |

Получить токен hh:

```bash
# на машине с Go, с CLIENT_ID/CLIENT_SECRET в .env
go run ./cmd/hhtoken -write-env
# скопируйте HH_ACCESS_TOKEN в .env на VPS
```

Рекомендуемые источники на VPS (стабильнее, чем Cloudflare/RSS с хоста):

```env
FETCHER_SOURCES=habr,hh
FETCHER_MAX_PAGES=5
FETCHER_LOG_FILE=
SCHEDULER_RUN_ON_START=0
```

---

## 4. Первый деплой

```bash
cd /opt/hhru-parser

# 1) Миграции (один раз)
docker compose -f docker-compose.prod.yml --profile setup run --rm migrate

# 2) Подтянуть образы с GHCR (или собрать локально, если CI ещё не гоняли)
docker compose -f docker-compose.prod.yml pull

# 3) Запуск
docker compose -f docker-compose.prod.yml up -d

# 4) Проверка
docker compose -f docker-compose.prod.yml ps
./scripts/smoke.sh   # BASE_URL=http://YOUR_VPS_IP
```

Откройте в браузере: `http://IP_ВАШЕГО_VPS/` — дашборд, вакансии, Market.

### Первичная загрузка данных (backfill)

После деплоя таблицы пустые или старые. Один раз с VPS (нужен образ fetcher):

```bash
docker compose -f docker-compose.prod.yml run --rm \
  -e FETCHER_MAX_PAGES=20 \
  -e FETCHER_HH_SKIP_DETAIL=true \
  scheduler /usr/local/bin/fetcher -days 30

docker compose -f docker-compose.prod.yml run --rm \
  scheduler /usr/local/bin/aggregator -days 30
```

Либо дождитесь cron (каждые 6 ч) — данные появятся постепенно.

Описания hh без `-skip-detail`:

```bash
docker compose -f docker-compose.prod.yml run --rm scheduler /usr/local/bin/hhdetails
```

(бинарник `hhdetails` нужно добавить в `Dockerfile.scheduler`, если используете — сейчас в scheduler только fetcher+aggregator; на VPS можно `go run` с хоста или расширить образ.)

---

## 5. Обновление версии

```bash
cd /opt/hhru-parser
git pull
# в .env задайте IMAGE_TAG=<sha из успешного CI> или оставьте latest
docker compose -f docker-compose.prod.yml pull
docker compose -f docker-compose.prod.yml up -d
./scripts/smoke.sh
```

При изменении схемы БД:

```bash
docker compose -f docker-compose.prod.yml --profile setup run --rm migrate
```

---

## 6. HTTPS (Let's Encrypt)

Вариант A — профиль **caddy** (отключите `gateway`, чтобы не занимать :80):

```bash
# .env
DOMAIN=trends.example.com
ACME_EMAIL=ops@example.com

docker compose -f docker-compose.prod.yml --profile tls up -d caddy api web postgres redis scheduler
```

DNS: A-запись `trends.example.com` → IP VPS.

Вариант B — внешний reverse proxy (Traefik / host nginx) — проксируйте на `gateway:80`.

---

## 7. Мониторинг и логи

```bash
# Статус
docker compose -f docker-compose.prod.yml ps

# Логи
docker compose -f docker-compose.prod.yml logs -f api
docker compose -f docker-compose.prod.yml logs -f scheduler

# Метрики API (с VPS)
curl -s http://127.0.0.1:8080/metrics   # если пробросили порт api, иначе через gateway/internal network
```

Полезные события в логах scheduler: `fetcher_run_complete`, `fetcher_source_complete`.

---

## 8. Firewall (ufw)

```bash
sudo ufw allow OpenSSH
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw enable
```

Не публикуйте Postgres (5432) и Redis (6379) наружу — в `docker-compose.prod.yml` они без `ports`.

---

## 9. Бэкап Postgres

```bash
docker exec $(docker compose -f docker-compose.prod.yml ps -q postgres) \
  pg_dump -U hhru hhru | gzip > hhru-$(date +%F).sql.gz
```

Восстановление — `gunzip` + `psql` в контейнер.

---

## 10. Troubleshooting

| Симптом | Решение |
|---------|---------|
| UI пустой, API 404 | Проверьте `gateway`, `curl http://localhost/healthz` |
| Fetcher падает на `arbeitnow` 403 | Уберите `arbeitnow` из `FETCHER_SOURCES` |
| `remoteok` timeout | Сеть VPS; увеличьте timeout или отключите источник |
| Scheduler не пишет в БД | `DATABASE_URL` должен быть `postgres:5432`, не `localhost` |
| `hh` 403 | Проверьте `HH_USER_AGENT`, OAuth токен |
| Образы не тянутся | `docker login ghcr.io`, lowercase `IMAGE_REGISTRY` |

---

## 11. Kubernetes (альтернатива)

Если VPS вырастет в кластер — тот же registry и чарт [`deploy/helm/hhru`](../deploy/helm/hhru), values [`values-prod.yaml`](../deploy/helm/hhru/values-prod.yaml). См. [README.md](../README.md#kubernetes--helm).

---

## Чеклист деплоя

- [ ] CI зелёный на `main`, образы в GHCR
- [ ] `.env` на VPS с паролями и `IMAGE_REGISTRY`
- [ ] `migrate` выполнен
- [ ] `docker compose up -d`, `smoke.sh` OK
- [ ] Backfill или ожидание cron
- [ ] DNS + HTTPS (опционально)
- [ ] Бэкап Postgres по расписанию
