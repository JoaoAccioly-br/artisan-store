# Doceria — Sistema de Gestão e Loja Online

Sistema completo para gestão de uma doceria (single-tenant), composto por:

1. **API Central (`api/`)** em Go + PostgreSQL (`chi`, `sqlc`, `pgx`, `goose`, SSE, OpenAPI Spec-First).
2. **App Desktop (`desktop/`)** em Wails v2 + Vue 3 + TypeScript para operação interna (pedidos em tempo real, cozinha/KDS, estoque híbrido, fichas técnicas, lotes de produção, entregas e relatórios).
3. **Loja Online / Landing (`web/`)** em Nuxt 3 + TypeScript com SSR/SSG, cardápio público, checkout com Pix online ou pagamento na entrega/retirada e acompanhamento de pedido.

> Para o plano completo de arquitetura e fases de implementação, consulte [ARQUITETURA.md](./ARQUITETURA.md) e os registros de decisão em [docs/adr/](./docs/adr/README.md).

## Pré-requisitos

- **Go** `1.27+`
- **Docker** e **Docker Compose**
- **Node.js** `20+` (validação OpenAPI com Redocly e fases de frontend)
- **Make**

## Setup inicial e execução local

1. Copie as variáveis de ambiente e ajuste conforme necessário:
   ```bash
   cp .env.example .env
   ```

2. Configure os hooks Git locais (Conventional Commits e validação de formatação/`.env`):
   ```bash
   make setup-hooks
   ```

3. Instale as ferramentas CLI de desenvolvimento (`golangci-lint`, `sqlc`, `goose`, `oapi-codegen`):
   ```bash
   make tools
   ```

4. Suba o banco PostgreSQL (ou use `make up-s3` para subir também o MinIO local):
   ```bash
   make up
   ```

5. Inicie a API localmente (aplica migrations automaticamente quando `AUTO_MIGRATE=true` e cria o admin inicial se não houver usuários):
   ```bash
   make dev-api
   ```

## Fluxo de desenvolvimento

- **Testes (com race detector e Testcontainers):** `make test` (ou `cd api && go test -short -race ./...` para somente testes unitários sem Docker)
- **Lint, `go vet` e `sqlc vet`:** `make lint`
- **Formatação Go:** `make fmt`
- **Validação do contrato OpenAPI:** `make lint-openapi`
- **Regeneração de código (`sqlc` + `oapi-codegen`):** `make generate` e verificação de drift com `make check-generate`
- **Migrations manuais:** `make migrate-up`, `make migrate-down`, `make migrate-status`
- **Lista completa de comandos:** `make help`
