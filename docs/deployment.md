# Production Deployment & Operations Runbook

This guide covers deploying **Artisan Store** on a single Linux VPS with Docker Compose, automatic HTTPS (Caddy), optional Prometheus monitoring, and automated PostgreSQL backups.

## Architecture Summary

- **Caddy 2** (`deploy/caddy/Caddyfile`): terminates HTTPS (Let's Encrypt ACME) on ports `80`/`443`, routes `WEB_DOMAIN` → `web:3000` and `API_DOMAIN` → `api:8080`, blocks `/metrics` publicly (`404`), and disables buffering/compression on `/api/v1/admin/orders/stream` (SSE).
- **Central API** (`api/Dockerfile`): multi-stage `golang:1.27-alpine` → `gcr.io/distroless/static-debian12:nonroot`, built-in `/app/server -healthcheck`, `AUTO_MIGRATE=true` on startup.
- **Online Store** (`web/Dockerfile`): multi-stage `node:24-alpine` non-root Nuxt 3 SSR server (`NUXT_API_BASE_INTERNAL=http://api:8080`).
- **PostgreSQL 16** (`postgres:16-alpine`): isolated inside the private Docker bridge network (`internal`), never exposed to the public internet.

---

## 1. Initial VPS Setup

### Prerequisites
- Linux VPS with Docker Engine + Docker Compose v2 (`docker compose version`)
- Two DNS `A` / `AAAA` records pointing to the VPS public IP:
  - `WEB_DOMAIN` (e.g., `doceria.example.com`)
  - `API_DOMAIN` (e.g., `api.doceria.example.com`)
- Firewall allowing inbound TCP `80`, `443`, UDP `443` (HTTP/3), and SSH (`22`)

### Configure Environment
```bash
git clone https://github.com/JoaoAccioly-br/artisan-store.git /opt/artisan-store
cd /opt/artisan-store
cp deploy/env.prod.example .env.prod
chmod 600 .env.prod
```

Edit `.env.prod` and replace every placeholder secret:
- `ACME_EMAIL`, `WEB_DOMAIN`, `API_DOMAIN`
- `POSTGRES_PASSWORD` and `DATABASE_URL` (use `sslmode=prefer` on the internal Docker bridge network, or `sslmode=require` if connecting to an external managed Postgres)
- `JWT_ACCESS_SECRET` (minimum 32 random characters; rejected in production if left at dev default)
- `CORS_ALLOWED_ORIGINS` (e.g., `https://doceria.example.com,wails://wails`)
- `SEED_ADMIN_EMAIL` / `SEED_ADMIN_PASSWORD` (used only when no admin user exists yet)
- `STORAGE_DRIVER` (`local` with persistent `uploads_data` volume, or `s3` for Cloudflare R2 / AWS S3)
- `PAYMENT_PROVIDER` (`pix` + real gateway credentials, or `fake` for staging)
- Optional `METRICS_AUTH_TOKEN` and `BACKUP_S3_URI`

### Validate & Start
```bash
docker compose --env-file .env.prod -f docker-compose.prod.yml config -q
make prod-up
```

Verify probes:
```bash
curl -fsS "https://api.doceria.example.com/healthz"
curl -fsS "https://api.doceria.example.com/readyz"
curl -fsS "https://doceria.example.com/robots.txt"
```

---

## 2. Observability (Prometheus & Probes)

- **Liveness**: `GET /healthz` (used by Distroless `HEALTHCHECK CMD ["/app/server", "-healthcheck"]`).
- **Readiness**: `GET /readyz` returns `503` immediately on `SIGTERM` (`draining: true`) or when PostgreSQL fails to respond within 2 seconds.
- **Metrics**: `GET /metrics` exposes HTTP request counts/latencies/in-flight gauges (labeled by low-cardinality chi route pattern), `pgxpool` stats, active SSE subscribers, and domain counters (orders created, status updates, expired reservations, stock alerts, Pix webhooks).

Start the optional local Prometheus scraper (bound exclusively to `127.0.0.1:9090`):
```bash
docker compose --env-file .env.prod -f docker-compose.prod.yml --profile monitoring up -d prometheus
```
Inspect via SSH tunnel: `ssh -L 9090:127.0.0.1:9090 user@vps-ip` and open `http://localhost:9090`.

---

## 3. PostgreSQL Backup & Restore

Backups use `pg_dump --format=custom --compress=6` with atomic file promotion, `pg_restore --list` integrity validation, `.sha256` checksums, `0700`/`0600` permissions, retention pruning (`BACKUP_RETENTION_DAYS`, default `14`), and optional off-site S3/R2 upload (`BACKUP_S3_URI`).

### Option A — Docker Compose Cron Service
```bash
docker compose --env-file .env.prod -f docker-compose.prod.yml --profile backup up -d backup
```

### Option B — Host `systemd` Timer
```bash
sudo cp deploy/systemd/artisan-backup.service deploy/systemd/artisan-backup.timer /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now artisan-backup.timer
```

### Manual Backup & Safe Restore
```bash
# Run an immediate backup inside the backup profile
docker compose --env-file .env.prod -f docker-compose.prod.yml --profile backup run --rm \
  --entrypoint /usr/local/bin/backup-postgres.sh backup

# Restore a dump (verifies SHA-256 + pg_restore --list before prompting for 'RESTORE' confirmation)
sh deploy/scripts/restore-postgres.sh /path/to/doceria_YYYYMMDDTHHMMSSZ.dump
```

---

## 4. Releases & CI/CD Workflows

| Workflow | Trigger | What It Does |
|---|---|---|
| [.github/workflows/ci.yml](../.github/workflows/ci.yml) | Push / PR to `main` | OpenAPI & Compose validation, Go lint/fmt/vet/sqlc, ≥ 70% `internal/service` coverage gate, Desktop Go + Vue tests, Web lint/typecheck/unit/Playwright E2E, and Docker Buildx verification |
| [.github/workflows/release.yml](../.github/workflows/release.yml) | Tag `v*` or manual dispatch | Publishes `ghcr.io/<repo>-api` and `ghcr.io/<repo>-web` images; builds Wails v2 Desktop packages for Linux (`webkit2_41`), Windows (NSIS), and macOS (universal) + `SHA256SUMS.txt` on GitHub Releases |
| [.github/workflows/deploy.yml](../.github/workflows/deploy.yml) | Manual `workflow_dispatch` | Connects to VPS over SSH (`StrictHostKeyChecking=yes`), runs optional pre-deploy Postgres backup, pulls pinned GHCR image tags, restarts services, and verifies `/readyz` + storefront health |
