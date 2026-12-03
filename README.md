<div align="center">

# Artisan Store — Management System & Online Storefront

**Full-stack operations platform and e-commerce storefront for an artisanal bakery / sweets shop**

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Wails v2](https://img.shields.io/badge/Desktop-Wails%20v2%20%2B%20Vue%203-CC0000?logo=vuedotjs&logoColor=white)](https://wails.io/)
[![Nuxt 3](https://img.shields.io/badge/Storefront-Nuxt%203%20SSR-00DC82?logo=nuxtdotjs&logoColor=white)](https://nuxt.com/)
[![OpenAPI 3](https://img.shields.io/badge/Contract-OpenAPI%203%20Spec--First-6BA539?logo=openapiinitiative&logoColor=white)](./docs/api/openapi.yaml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](#license)

**English** · [Português (BR)](./README.pt-BR.md)

</div>

---

## Overview

**Artisan Store** (*Doceria*) is a production-oriented, single-tenant monorepo connecting three synchronized applications through a single **Spec-First OpenAPI 3 contract**:

1. **Central API (`api/`)** — Go + `chi` + PostgreSQL 16 (`pgx/v5`, `sqlc`, `goose`), handling domain state machines, concurrency-safe hybrid inventory, fixed-point costing, idempotent Pix checkout with 15-minute TTL reservations, RBAC, real-time SSE, and Prometheus metrics.
2. **Staff Desktop App (`desktop/`)** — Wails v2 (Go + Vue 3 + Pinia + Tailwind CSS) for daily internal operations: live Orders Kanban, POS/counter order entry, Kitchen Display System (KDS), deliveries, hybrid inventory & recipes/BOM, production batches, financial margin reports, and native 80mm ESC/POS or HTML/PDF receipt printing.
3. **Online Storefront (`web/`)** — Nuxt 3 SSR + TypeScript + Tailwind CSS + Pinia with SEO (`sitemap.xml`, `robots.txt`, Open Graph), mobile-first catalog, persisted cart, ZIP/neighborhood delivery quote, Pix QR Code with live countdown or pay-on-delivery/pickup, and token-based order tracking without login.

---

## Visual Showcase

### Online Storefront (`web/` — Nuxt 3 SSR)

| Storefront Home & Featured Items | Public Catalog & Filters |
|---|---|
| ![Online Store Home](./docs/assets/web-home.png) | ![Online Store Menu](./docs/assets/web-menu.png) |

| Real-Time Order Tracking & Dynamic Pix QR Code (15-min TTL Countdown) |
|---|
| ![Order Tracking with Pix QR Code](./docs/assets/web-checkout-pix.png) |

### Internal Desktop App (`desktop/` — Wails v2 + Vue 3)

| Live Orders Kanban (SSE Real-Time Bridge) | Kitchen Display System (KDS) |
|---|---|
| ![Desktop Orders Kanban](./docs/assets/desktop-kanban.png) | ![Desktop Kitchen Display System](./docs/assets/desktop-kds.png) |

| Hybrid Inventory, Milli-Unit Materials & Low-Stock Alerts |
|---|
| ![Desktop Hybrid Inventory](./docs/assets/desktop-inventory.png) |

> Screenshots are generated directly from the live Nuxt and Vue applications via `make screenshots` ([docs/assets/README.md](./docs/assets/README.md)).

---

## Architecture

No frontend talks directly to PostgreSQL. Both the Nuxt storefront and Wails desktop app consume the central Go API over HTTPS, while Wails runs a thin Go layer to store JWT tokens in the OS keyring and maintain the authenticated SSE stream.

```mermaid
flowchart TB
    Customer["Customer (Browser / Mobile)"] -->|HTTPS| Caddy["Caddy 2 (Auto-HTTPS Reverse Proxy)"]
    Staff["Staff (Admin / Kitchen / Courier)"] --> Desktop["Desktop App (Wails v2 + Vue 3)"]

    Caddy -->|"WEB_DOMAIN"| Web["Online Store (Nuxt 3 SSR)"]
    Caddy -->|"API_DOMAIN (Unbuffered SSE)"| API["Central API (Go + chi)"]
    Desktop -->|"HTTPS REST + JWT / SSE"| Caddy
    Web -->|"Internal HTTP SSR"| API

    API -->|"pgx/v5 + sqlc"| DB[("PostgreSQL 16 (21 tables)")]
    API -->|"Charge / HMAC Webhook"| Pix["Pix Payment Gateway"]
    API -->|"Local Volume or S3 / R2"| Storage["Image Storage"]
    Prom["Prometheus (Optional)"] -.->|"/metrics (internal)"| API
```

### Detailed Diagrams & Docs

- **C4 Level 1 — System Context:** [docs/diagrams/c4-context.md](./docs/diagrams/c4-context.md)
- **C4 Level 2 — Container Architecture:** [docs/diagrams/c4-containers.md](./docs/diagrams/c4-containers.md)
- **Entity-Relationship Diagram (all 21 PostgreSQL tables):** [docs/diagrams/er-diagram.md](./docs/diagrams/er-diagram.md)
- **Sequence Diagram — Idempotent Pix Checkout, Stock TTL & SSE:** [docs/diagrams/order-pix-sse-flow.md](./docs/diagrams/order-pix-sse-flow.md)
- **Architecture Summary & Production Runbook:** [docs/architecture.md](./docs/architecture.md) · [docs/deployment.md](./docs/deployment.md)

---

## Key Architectural Decisions & Trade-offs

All core design choices are recorded as Architecture Decision Records in [docs/adr/](./docs/adr/README.md):

| ADR | Decision | Why / Key Trade-off |
|---|---|---|
| [ADR-001](./docs/adr/ADR-001-client-server-architecture-and-wails-v2.md) | **Client-Server + Wails v2 Go SSE Bridge** | Lightweight cross-platform binaries and uniform Go stack. Terminating SSE in Go lets the app send `Authorization: Bearer` headers (unsupported by browser `EventSource`) and keep JWTs in the OS keyring. *Trade-off:* requires network connectivity in v1. |
| [ADR-002](./docs/adr/ADR-002-sqlc-pgx-over-orm.md) | **`sqlc` + `pgx/v5` + `goose` over ORM** | Compile-time type-safe SQL with explicit control over `SELECT ... FOR UPDATE`, CTEs, analytical margin queries, and `pgx.Tx` transactions — zero accidental N+1 queries. *Trade-off:* dynamic filters require explicit `sqlc.narg` SQL. |
| [ADR-003](./docs/adr/ADR-003-uuidv7-and-order-number.md) | **`UUIDv7` PKs + `BIGSERIAL order_number` + `public_token`** | Chronological B-Tree index locality without leaking sales volume on public URLs, paired with human-friendly `#1042` order numbers and random tracking tokens. |
| [ADR-004](./docs/adr/ADR-004-hybrid-inventory-and-ttl-reservation.md) | **Hybrid Inventory, Fixed-Point Math & Canonical Lock Order** | Separates `pronta_entrega` (variant stock replenished by production batches) from `sob_encomenda` (direct recipe material reservation). Uses integer `*_milli`, `*_cents`, `avg_cost_micro_cents`, and Go `math/big` for exact half-up batch costing, plus canonical lock ordering (`products → product_variants → recipes → materials`) to eliminate deadlocks. |
| [ADR-005](./docs/adr/ADR-005-openapi-spec-first-and-offset-pagination.md) | **OpenAPI 3 Spec-First + `limit/offset` Pagination** | Single contract (`docs/api/openapi.yaml`) generates Go server/client (`oapi-codegen`) and TypeScript types (`openapi-typescript`) with drift verification in CI. |
| [ADR-006](./docs/adr/ADR-006-observability-and-single-vps-deployment.md) | **Isolated Prometheus Registry, `/readyz` Drain & Single-VPS Caddy Stack** | Low-cardinality chi `RoutePattern()` HTTP metrics, `pgxpool` & SSE gauges, `distroless` API container with built-in `-healthcheck`, uncompressed Caddy SSE proxying, and POSIX `pg_dump -Fc` backups verified with `pg_restore --list`. |

---

## Core Capabilities

- **Orders & State Machine:** Validated transitions (`novo → confirmado → em_preparo → pronto → saiu_para_entrega → entregue/retirado`, or `cancelado` with explicit restock vs. kitchen loss choice), immutable price/cost snapshots on `order_items`, `Idempotency-Key` deduplication, and 15-minute Pix TTL expiration worker.
- **Hybrid Inventory & Recipes:** Raw materials in integer milli-units (`g`, `ml`, `un`), weighted average unit cost updated on purchase entries, bills of materials (`recipes` / `recipe_items`) with margin simulator, atomic `production_batches`, and an immutable `stock_movements` audit ledger.
- **Security & LGPD:** Argon2id password hashing, 15-minute JWT access tokens + rotating hashed refresh tokens with reuse detection, fail-closed RBAC per OpenAPI `operationId` (`admin`, `atendente`, `cozinha`, `entregador`), per-route rate limiting, HMAC-SHA256 Pix webhooks over raw bytes, and soft-anonymization for customers.
- **Quality & CI/CD:** Race-detector test suites (`go test -race`), Testcontainers PostgreSQL integration & concurrency tests, hard **≥ 70% service coverage gate** in CI, Vitest component suites (Desktop + Web), Playwright E2E storefront tests, GHCR Docker image publishing, and Linux/Windows/macOS Wails releases.

---

## Quick Start (`make dev`)

### Prerequisites
- **Go** `1.27+`
- **Node.js** `24+` (Web storefront requires Node ≥ 22; Desktop frontend uses Node 20+)
- **Docker** & **Docker Compose v2**
- **Make** (and **Wails v2 CLI** if running the native desktop window)

### Run Locally in One Command
```bash
# 1. Clone and configure environment variables
cp .env.example .env

# 2. (Optional) Install Go CLI dev tools & local Git hooks
make tools
make setup-hooks

# 3. Install frontend dependencies (first time only)
(cd web && npm ci)
(cd desktop/frontend && npm ci)

# 4. Start PostgreSQL + Go API (:8080) + Nuxt Storefront (:3000) together
make dev
```

In a second terminal, launch the native Wails desktop app:
```bash
make dev-desktop
```

### Common Validation Commands
```bash
make test-coverage     # Full Go API suite (-race + Testcontainers) & ≥ 70% service coverage gate
make lint              # golangci-lint, go vet, sqlc vet
make lint-openapi      # Redocly OpenAPI 3 contract validation
make generate          # Regenerate sqlc + oapi-codegen Go bindings
make test-desktop      # Desktop Go (-race) + Vue Vitest suite
make test-web          # Web Nuxt Vitest unit tests
make test-web-e2e      # Web Playwright E2E checkout & Pix flow
make docker-build-api  # Build Distroless API production image
make docker-build-web  # Build Nuxt SSR production image
make help              # List all available Makefile targets
```

For production HTTPS deployment, Prometheus monitoring, and PostgreSQL backup/restore procedures, see **[docs/deployment.md](./docs/deployment.md)**.

---

## Repository Structure

```text
artisan-store/
├── api/                    # Central Go API (chi, sqlc, pgx, goose, SSE, Prometheus, Distroless Dockerfile)
├── desktop/                # Staff Desktop App (Wails v2 Go backend + Vue 3 / Pinia / Tailwind frontend)
├── web/                    # Public Online Storefront (Nuxt 3 SSR, Pinia, Playwright E2E, Dockerfile)
├── docs/
│   ├── api/openapi.yaml    # Single Spec-First OpenAPI 3 contract
│   ├── adr/                # Architecture Decision Records (ADR-001 .. ADR-006)
│   ├── diagrams/           # GitHub-native Mermaid C4, ER, and Sequence diagrams
│   ├── assets/             # Automated portfolio screenshots
│   ├── architecture.md     # High-level architecture overview
│   └── deployment.md       # Single-VPS production & backup runbook
├── deploy/                 # Caddyfile, Prometheus config, Postgres backup/restore scripts, systemd timers
├── scripts/                # Unified dev launcher, CI coverage gate, Playwright screenshot generator
├── docker-compose.yml      # Local development Postgres (+ optional MinIO S3 profile)
├── docker-compose.prod.yml # Production stack (Postgres + API + Web + Caddy HTTPS + optional Monitoring/Backup)
├── Makefile                # Developer & operations shortcuts
└── .github/workflows/      # CI, GHCR + Wails cross-platform Release, manual VPS Deploy
```

---

## Future Evolutions

Architectural hooks are already in place to evolve the platform beyond v1:

1. **Offline-First Desktop Mode (SQLite + Sync):** Cache the catalog and queue POS counter orders locally in SQLite during internet outages, reconciling with the central API via `Idempotency-Key` and conflict policies upon reconnection.
2. **Multi-Store / Multi-Tenant Support:** Introduce a `tenant_id` scoping layer (with PostgreSQL Row-Level Security policies), per-store domains/branding, and tenant-partitioned SSE topics (replacing the in-memory broker with Redis Pub/Sub or PostgreSQL `LISTEN/NOTIFY`).
3. **Dedicated Courier Mobile App & Live GPS:** Add a lightweight PWA/mobile courier interface with bidirectional **WebSocket** telemetry (keeping SSE for unidirectional kitchen/admin order feeds, as noted in ADR-001).
4. **Official WhatsApp Cloud API Notifications:** Trigger automated opt-in order status messages (`confirmado`, `saiu_para_entrega`, `pronto`) via an async outbox worker consuming the same domain event pipeline as SSE.

---

## License

MIT — see [docs/api/openapi.yaml](./docs/api/openapi.yaml) and repository metadata.
