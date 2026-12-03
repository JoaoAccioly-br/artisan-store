.PHONY: help up up-s3 down logs ps tools setup-hooks lint lint-openapi fmt test test-coverage generate check-generate migrate-up migrate-down migrate-status dev-api generate-desktop lint-desktop test-desktop dev-desktop build-desktop generate-web lint-web test-web test-web-e2e dev-web build-web docker-build-api docker-build-web prod-up prod-down backup-db restore-db

# Carregamento seguro de .env em shell POSIX (evita truncamento de '#' e expansão de '$' do Make include)
LOAD_ENV := set -a; [ -f .env ] && . ./.env; set +a
DEFAULT_DATABASE_URL := postgres://doceria:doceria_dev_password@localhost:5432/doceria?sslmode=disable
GOOSE_DIR := api/db/migrations

# Versões fixadas compatíveis com Go 1.27+
GOLANGCI_LINT_VERSION := v2.15.0
SQLC_VERSION := v1.31.1
GOOSE_VERSION := v3.30.1
OAPI_CODEGEN_VERSION := v2.8.2
WAILS_VERSION := v2.17.1
REDOCLY_CLI_VERSION := 1.34.5

help: ## Mostra os comandos disponíveis
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-18s\033[0m %s\n", $$1, $$2}'

.PHONY: dev screenshots

dev: ## Sobe Postgres + API Go + Loja Nuxt em um único comando (Ctrl+C encerra)
	bash scripts/dev.sh

screenshots: ## Regenera os screenshots de portfólio em docs/assets/ via Playwright
	node scripts/capture-screenshots.mjs

up: ## Sobe os containers de infraestrutura (Postgres)
	docker compose up -d

up-s3: ## Sobe Postgres + MinIO local (profile s3) para testar driver S3
	docker compose --profile s3 up -d

down: ## Para e remove os containers
	docker compose --profile s3 down

logs: ## Exibe logs dos containers
	docker compose logs -f

ps: ## Lista status dos containers
	docker compose ps

tools: ## Instala ferramentas CLI de desenvolvimento (golangci-lint, sqlc, goose, oapi-codegen, wails)
	@echo "Instalando golangci-lint $(GOLANGCI_LINT_VERSION)..."
	@curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $$(go env GOPATH)/bin $(GOLANGCI_LINT_VERSION)
	@echo "Instalando sqlc $(SQLC_VERSION)..."
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)
	@echo "Instalando goose $(GOOSE_VERSION)..."
	go install github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION)
	@echo "Instalando oapi-codegen $(OAPI_CODEGEN_VERSION)..."
	go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VERSION)
	@echo "Instalando wails $(WAILS_VERSION)..."
	go install github.com/wailsapp/wails/v2/cmd/wails@$(WAILS_VERSION)

setup-hooks: ## Configura os hooks Git locais (.githooks)
	git config core.hooksPath .githooks
	chmod +x .githooks/*
	@echo "Git hooks configurados em .githooks/"

lint: ## Executa golangci-lint, go vet e sqlc vet na API
	cd api && golangci-lint run --config ../.golangci.yml ./...
	cd api && go vet ./...
	cd api && sqlc vet

lint-openapi: ## Valida a especificação OpenAPI com Redocly CLI
	npx --yes @redocly/cli@$(REDOCLY_CLI_VERSION) lint docs/api/openapi.yaml

fmt: ## Formata o código Go da API (exclui arquivos *.gen.go)
	cd api && golangci-lint fmt --config ../.golangci.yml ./...

test: ## Executa a suíte completa de testes da API com race detector
	cd api && go test -race -v ./...

test-coverage: ## Executa testes da API e valida cobertura mínima (>= 70%) em internal/service
	bash scripts/check-api-coverage.sh

generate: ## Regenera código Go a partir do sqlc e do contrato OpenAPI
	cd api && sqlc generate
	cd api && go generate ./...

check-generate: ## Verifica drift de código gerado (sqlc diff)
	cd api && sqlc diff

migrate-up: ## Aplica todas as migrations pendentes
	@$(LOAD_ENV); goose -dir $(GOOSE_DIR) postgres "$${DATABASE_URL:-$(DEFAULT_DATABASE_URL)}" up

migrate-down: ## Reverte a última migration
	@$(LOAD_ENV); goose -dir $(GOOSE_DIR) postgres "$${DATABASE_URL:-$(DEFAULT_DATABASE_URL)}" down

migrate-status: ## Exibe o status das migrations
	@$(LOAD_ENV); goose -dir $(GOOSE_DIR) postgres "$${DATABASE_URL:-$(DEFAULT_DATABASE_URL)}" status

dev-api: ## Inicia a API localmente
	cd api && go run ./cmd/server

generate-desktop: ## Regenera cliente OpenAPI Go e tipos TypeScript do desktop
	cd desktop && go generate ./...
	cd desktop/frontend && npm run generate:api

lint-desktop: ## Executa linters, formatação e typecheck no app desktop (Go + Vue)
	cd desktop && golangci-lint run --config ../.golangci.yml ./internal/... .
	cd desktop && golangci-lint fmt --config ../.golangci.yml --diff ./internal/... .
	cd desktop && go vet ./internal/...
	cd desktop/frontend && npm run format:check
	cd desktop/frontend && npm run typecheck
	cd desktop/frontend && npm run lint

test-desktop: ## Executa testes Go e Vitest do app desktop
	cd desktop && go test -race ./internal/...
	cd desktop/frontend && npm run test

dev-desktop: ## Inicia o app desktop em modo desenvolvimento Wails (Linux webkit2_41)
	@WAILS_BIN="$$(command -v wails 2>/dev/null || true)"; \
	if [ -z "$$WAILS_BIN" ] && [ -x "$$(go env GOPATH)/bin/wails" ]; then \
		WAILS_BIN="$$(go env GOPATH)/bin/wails"; \
	fi; \
	if [ -z "$$WAILS_BIN" ]; then \
		echo "ERRO: CLI 'wails' não encontrada no PATH nem em $$(go env GOPATH)/bin." >&2; \
		echo "      Instale com: make tools  (ou: go install github.com/wailsapp/wails/v2/cmd/wails@$(WAILS_VERSION))" >&2; \
		exit 1; \
	fi; \
	cd desktop && "$$WAILS_BIN" dev -tags webkit2_41

build-desktop: ## Compila o frontend e o binário desktop Wails para Linux (webkit2_41)
	cd desktop/frontend && npm run build
	cd desktop && mkdir -p build/bin && go build -tags desktop,production,webkit2_41 -o build/bin/artisan-store-desktop .

generate-web: ## Regenera os tipos TypeScript da loja web a partir do contrato OpenAPI
	cd web && npm run generate:api

lint-web: ## Executa Prettier, ESLint e typecheck na loja web Nuxt
	cd web && npm run format:check
	cd web && npm run lint
	cd web && npm run typecheck

test-web: ## Executa testes unitários Vitest da loja web
	cd web && npm run test

test-web-e2e: ## Executa testes E2E Playwright da loja web
	cd web && npm run test:e2e

dev-web: ## Inicia o servidor de desenvolvimento da loja web Nuxt
	cd web && npm run dev

build-web: ## Compila a loja web Nuxt para produção
	cd web && npm run build

docker-build-api: ## Constrói a imagem Docker multi-stage (Distroless) da API
	docker build -t artisan-store-api:local ./api

docker-build-web: ## Constrói a imagem Docker multi-stage da loja Nuxt
	docker build -t artisan-store-web:local ./web

prod-up: ## Sobe a stack de produção (Postgres, API, Web e Caddy HTTPS) usando .env.prod
	docker compose --env-file .env.prod -f docker-compose.prod.yml up -d

prod-down: ## Para a stack de produção
	docker compose --env-file .env.prod -f docker-compose.prod.yml --profile monitoring --profile backup down

backup-db: ## Executa backup manual do PostgreSQL (usa DATABASE_URL ou variáveis PG*)
	sh deploy/scripts/backup-postgres.sh

restore-db: ## Restaura um arquivo .dump no PostgreSQL (ex.: make restore-db DUMP=backups/doceria.dump)
	@test -n "$(DUMP)" || (echo "Informe DUMP=/caminho/do/arquivo.dump" >&2; exit 1)
	sh deploy/scripts/restore-postgres.sh "$(DUMP)"
