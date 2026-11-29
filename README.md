# Doceria — Management System & Online Store

Complete management system for an artisanal sweets shop (single-tenant), composed of:

1. **Central API (`api/`)** in Go + PostgreSQL (`chi`, `sqlc`, `pgx`, `goose`, SSE, OpenAPI Spec-First).
2. **Desktop App (`desktop/`)** in Wails v2 + Vue 3 + TypeScript for internal operations (real-time orders, kitchen/KDS, hybrid inventory, recipes/bills of materials, production batches, deliveries, and reports).
3. **Online Store / Landing Page (`web/`)** in Nuxt 3 + TypeScript with SSR/SSG, public menu, checkout with online Pix or payment on delivery/pickup, and order tracking.

> For the full architecture plan and implementation phases, see [ARQUITETURA.md](./ARQUITETURA.md) and the Architecture Decision Records in [docs/adr/](./docs/adr/README.md).

## Prerequisites

- **Go** `1.27+`
- **Docker** and **Docker Compose**
- **Node.js** `20+` (OpenAPI validation with Redocly and frontend phases)
- **Make**

## Initial Setup & Local Run

1. Copy the environment variables file and adjust as needed:
   ```bash
   cp .env.example .env
   ```

2. Configure the local Git hooks (Conventional Commits and formatting/`.env` checks):
   ```bash
   make setup-hooks
   ```

3. Install the development CLI tools (`golangci-lint`, `sqlc`, `goose`, `oapi-codegen`):
   ```bash
   make tools
   ```

4. Start the PostgreSQL database (or use `make up-s3` to also start a local MinIO instance):
   ```bash
   make up
   ```

5. Start the API locally (automatically applies migrations when `AUTO_MIGRATE=true` and creates the initial admin user if no users exist):
   ```bash
   make dev-api
   ```

## Development Workflow

- **Tests (with race detector and Testcontainers):** `make test` (or `cd api && go test -short -race ./...` for unit tests only without Docker)
- **Lint, `go vet`, and `sqlc vet`:** `make lint`
- **Go formatting:** `make fmt`
- **OpenAPI contract validation:** `make lint-openapi`
- **Code regeneration (`sqlc` + `oapi-codegen`):** `make generate` and drift check with `make check-generate`
- **Manual migrations:** `make migrate-up`, `make migrate-down`, `make migrate-status`
- **Full list of commands:** `make help`
