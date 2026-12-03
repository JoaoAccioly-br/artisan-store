# C4 Model — Level 2: Container Architecture

> Runtime containers, internal networks, real-time bridges, and optional observability/backup services deployed in production (`docker-compose.prod.yml`).

```mermaid
flowchart TB
    Browser["Customer Browser<br/>(Desktop / Mobile)"]

    subgraph DesktopHost["Staff Workstation (Linux / Windows / macOS)"]
        subgraph WailsApp["Desktop App — Wails v2"]
            VueUI["Vue 3 + Pinia + Tailwind UI<br/>Kanban, KDS, POS, Inventory, Recipes, Reports"]
            WailsGo["Go Thin Backend (desktop/app.go)<br/>OS Keyring, OpenAPI SessionClient,<br/>Go SSE Bridge, ESC/POS 80mm Printer, OS Notifier"]
            VueUI <-->|"Wails IPC Bindings & runtime.EventsEmit"| WailsGo
        end
    end

    subgraph VPS["Production Host — Single VPS (docker-compose.prod.yml)"]
        Caddy["Caddy 2 Reverse Proxy<br/>Automatic Let's Encrypt HTTPS<br/>Blocks /metrics publicly and flushes SSE uncompressed"]

        subgraph InternalNet["Isolated Docker Bridge Network (internal)"]
            Web["Online Store — Nuxt 3 SSR<br/>(Node 24 Alpine, non-root, :3000)<br/>SEO, Cart, Checkout, Order Tracking"]
            API["Central API — Go + chi<br/>(Distroless non-root, :8080)<br/>REST, RBAC, SSE Broker, Reservation Worker,<br/>/healthz, /readyz, /metrics"]
            DB[("PostgreSQL 16 Alpine<br/>21 tables, UUIDv7 PKs,<br/>pessimistic row locks, CHECK constraints")]
            Uploads[("uploads_data Volume<br/>Local product images (or S3/R2)")]

            Prom["Prometheus (profile: monitoring)<br/>Scrapes api:8080/metrics every 15s<br/>Bound to 127.0.0.1:9090"]
            Backup["Backup Cron (profile: backup)<br/>Daily pg_dump -Fc + pg_restore --list<br/>Retention rotation + optional S3/R2"]
        end
    end

    PixGW["Pix Payment Gateway<br/>(or FakeProvider in dev)"]

    Browser -->|"HTTPS (WEB_DOMAIN)"| Caddy
    Browser -->|"HTTPS REST (API_DOMAIN)"| Caddy
    WailsGo -->|"HTTPS REST + Bearer JWT"| Caddy
    WailsGo <-->|"Authenticated SSE (/orders/stream)"| Caddy

    Caddy -->|"HTTP :3000"| Web
    Caddy -->|"HTTP :8080 (flush_interval -1 for SSE)"| API
    Web -->|"SSR Internal HTTP (api:8080)"| API

    API -->|"pgx/v5 + sqlc (sslmode=prefer)"| DB
    API -->|"Read / Write"| Uploads
    API <-->|"Create charge / HMAC Webhook"| PixGW

    Prom -.->|"HTTP GET /metrics (+ optional Bearer)"| API
    Backup -.->|"pg_dump -Fc"| DB
```

## Container Responsibilities

- **Caddy 2 (`deploy/caddy/Caddyfile`)**: Terminates TLS automatically via ACME, routes `WEB_DOMAIN` → `web:3000` and `API_DOMAIN` → `api:8080`, blocks `/metrics` with `404` on the public internet, and proxies `/api/v1/admin/orders/stream` without response compression and with `flush_interval -1`.
- **Central API (`api/Dockerfile`)**: Multi-stage `golang:1.27-alpine` → `gcr.io/distroless/static-debian12:nonroot` image with embedded `goose` migrations and a built-in `/app/server -healthcheck` probe. Runs both the HTTP/SSE server and the periodic Pix reservation expiration worker.
- **Online Store (`web/Dockerfile`)**: Multi-stage `node:24-alpine` non-root SSR server using `NUXT_API_BASE_INTERNAL=http://api:8080` for fast server-side rendering and `NUXT_PUBLIC_API_BASE=https://<API_DOMAIN>` for browser interactions.
- **Desktop App (`desktop/`)**: Native cross-platform Wails v2 binary. Its Go layer stores JWT access/refresh tokens in the OS keyring and terminates the authenticated SSE stream (solving browser `EventSource` lack of `Authorization` header support), forwarding live events to Vue via `runtime.EventsEmit`.
- **Optional Profiles**: `--profile monitoring` starts Prometheus bound exclusively to `127.0.0.1:9090`; `--profile backup` runs `deploy/scripts/backup-postgres.sh` on a configurable cron schedule (or via host `systemd` timer).
