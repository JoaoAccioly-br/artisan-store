<div align="center">

# Artisan Store (Doceria) — Sistema de Gestão & Loja Online

**Plataforma full-stack de operação interna e loja online para doceria artesanal**

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Wails v2](https://img.shields.io/badge/Desktop-Wails%20v2%20%2B%20Vue%203-CC0000?logo=vuedotjs&logoColor=white)](https://wails.io/)
[![Nuxt 3](https://img.shields.io/badge/Loja%20Online-Nuxt%203%20SSR-00DC82?logo=nuxtdotjs&logoColor=white)](https://nuxt.com/)
[![OpenAPI 3](https://img.shields.io/badge/Contrato-OpenAPI%203%20Spec--First-6BA539?logo=openapiinitiative&logoColor=white)](./docs/api/openapi.yaml)
[![License: MIT](https://img.shields.io/badge/Licen%C3%A7a-MIT-blue.svg)](#licença)

[English](./README.md) · **Português (BR)**

</div>

---

## Visão Geral

O **Artisan Store** (*Doceria*) é um monorepo single-tenant voltado para produção que integra três aplicações sincronizadas por um único **contrato OpenAPI 3 (Spec-First)**:

1. **API Central (`api/`)** — Go + `chi` + PostgreSQL 16 (`pgx/v5`, `sqlc`, `goose`), concentrando máquina de estados de pedidos, estoque híbrido seguro sob concorrência, custeio em ponto fixo, checkout Pix idempotente com reserva TTL de 15 minutos, RBAC, eventos em tempo real via SSE e métricas Prometheus.
2. **App Desktop (`desktop/`)** — Wails v2 (Go + Vue 3 + Pinia + Tailwind CSS) para operação diária da loja: Kanban de pedidos em tempo real, lançamento de pedidos no balcão/telefone, tela da Cozinha (KDS), entregas, estoque híbrido, fichas técnicas/receitas, lotes de produção, relatórios de margem real e impressão de comanda 80mm (ESC/POS ou HTML/PDF).
3. **Loja Online / Landing Page (`web/`)** — Nuxt 3 SSR + TypeScript + Tailwind CSS + Pinia com SEO (`sitemap.xml`, `robots.txt`, Open Graph), cardápio mobile-first, carrinho persistido, cotação de frete por CEP/bairro, pagamento Pix com QR Code + contagem regressiva ou na entrega/retirada, e acompanhamento público de pedido via token (sem exigir cadastro).

---

## Telas do Sistema

### Loja Online (`web/` — Nuxt 3 SSR)

| Página Inicial e Destaques | Cardápio Público e Filtros |
|---|---|
| ![Home da Loja Online](./docs/assets/web-home.png) | ![Cardápio da Loja Online](./docs/assets/web-menu.png) |

| Acompanhamento de Pedido com QR Code Pix Dinâmico e Timer de Reserva (15 min) |
|---|
| ![Acompanhamento de Pedido com Pix](./docs/assets/web-checkout-pix.png) |

### Aplicativo Desktop (`desktop/` — Wails v2 + Vue 3)

| Painel Kanban em Tempo Real (Ponte SSE em Go) | Tela da Cozinha (KDS) |
|---|---|
| ![Kanban de Pedidos Desktop](./docs/assets/desktop-kanban.png) | ![Cozinha KDS Desktop](./docs/assets/desktop-kds.png) |

| Estoque Híbrido, Insumos em Milésimos e Alertas de Estoque Mínimo |
|---|
| ![Estoque Híbrido Desktop](./docs/assets/desktop-inventory.png) |

> Os screenshots acima são gerados automaticamente a partir das aplicações Nuxt e Vue reais via `make screenshots` ([docs/assets/README.md](./docs/assets/README.md)).

---

## Arquitetura

Nenhum frontend acessa o PostgreSQL diretamente. Tanto a loja Nuxt quanto o app Desktop Wails consomem a API Go central via HTTPS; no Desktop, a camada Go do Wails protege os tokens JWT no keyring do sistema operacional e mantém o stream SSE autenticado.

```mermaid
flowchart TB
    Customer["Cliente (Navegador / Mobile)"] -->|HTTPS| Caddy["Caddy 2 (Reverse Proxy Auto-HTTPS)"]
    Staff["Equipe (Admin / Cozinha / Entregador)"] --> Desktop["App Desktop (Wails v2 + Vue 3)"]

    Caddy -->|"WEB_DOMAIN"| Web["Loja Online (Nuxt 3 SSR)"]
    Caddy -->|"API_DOMAIN (SSE sem buffer)"| API["API Central (Go + chi)"]
    Desktop -->|"HTTPS REST + JWT / SSE"| Caddy
    Web -->|"HTTP Interno SSR"| API

    API -->|"pgx/v5 + sqlc"| DB[("PostgreSQL 16 (21 tabelas)")]
    API -->|"Cobrança / Webhook HMAC"| Pix["Gateway Pix"]
    API -->|"Volume Local ou S3 / R2"| Storage["Storage de Imagens"]
    Prom["Prometheus (Opcional)"] -.->|"/metrics (interno)"| API
```

### Diagramas e Documentação Técnica

- **C4 Nível 1 — Contexto do Sistema:** [docs/diagrams/c4-context.md](./docs/diagrams/c4-context.md)
- **C4 Nível 2 — Arquitetura de Contêineres:** [docs/diagrams/c4-containers.md](./docs/diagrams/c4-containers.md)
- **Diagrama Entidade-Relacionamento (todas as 21 tabelas):** [docs/diagrams/er-diagram.md](./docs/diagrams/er-diagram.md)
- **Diagrama de Sequência — Checkout Pix Idempotente, TTL e SSE:** [docs/diagrams/order-pix-sse-flow.md](./docs/diagrams/order-pix-sse-flow.md)
- **Resumo Arquitetural e Runbook de Produção:** [docs/architecture.md](./docs/architecture.md) · [docs/deployment.md](./docs/deployment.md)

---

## Principais Decisões Arquiteturais e Trade-offs

As decisões técnicas estruturantes estão documentadas como ADRs em [docs/adr/](./docs/adr/README.md):

| ADR | Decisão | Motivação e Trade-off |
|---|---|---|
| [ADR-001](./docs/adr/ADR-001-client-server-architecture-and-wails-v2.md) | **Cliente-Servidor + Ponte SSE no Go (Wails v2)** | Binários multiplataforma leves e stack Go uniforme. Terminar o SSE no processo Go permite enviar `Authorization: Bearer` (indisponível no `EventSource` do navegador) e guardar tokens no keyring do SO. *Trade-off:* requer rede ativa na v1. |
| [ADR-002](./docs/adr/ADR-002-sqlc-pgx-over-orm.md) | **`sqlc` + `pgx/v5` + `goose` em vez de ORM** | SQL verificado em tempo de compilação com controle explícito de `SELECT ... FOR UPDATE`, CTEs, relatórios de margem e transações `pgx.Tx`, evitando N+1 acidentais. *Trade-off:* filtros dinâmicos exigem SQL explícito (`sqlc.narg`). |
| [ADR-003](./docs/adr/ADR-003-uuidv7-and-order-number.md) | **PKs `UUIDv7` + `order_number` sequencial + `public_token`** | Localidade cronológica nos índices B-Tree sem expor volume de vendas nas rotas públicas, combinada a números amigáveis (`#1042`) e tokens aleatórios de rastreio. |
| [ADR-004](./docs/adr/ADR-004-hybrid-inventory-and-ttl-reservation.md) | **Estoque Híbrido, Ponto Fixo e Ordem Canônica de Locks** | Separa `pronta_entrega` (reposto por lotes de produção) de `sob_encomenda` (reserva direta de insumos da ficha técnica). Usa inteiros (`*_milli`, `*_cents`, `avg_cost_micro_cents`) e `math/big` para custeio exato sem float, com ordem canônica de locks (`products → product_variants → recipes → materials`) eliminando deadlocks. |
| [ADR-005](./docs/adr/ADR-005-openapi-spec-first-and-offset-pagination.md) | **OpenAPI 3 Spec-First + Paginação `limit/offset`** | Contrato único (`docs/api/openapi.yaml`) gerando servidor/cliente Go (`oapi-codegen`) e tipos TypeScript (`openapi-typescript`) com validação de drift no CI. |
| [ADR-006](./docs/adr/ADR-006-observability-and-single-vps-deployment.md) | **Prometheus Isolado, `/readyz` com Drain e Deploy Single-VPS com Caddy** | Métricas HTTP de baixa cardinalidade (`chi RoutePattern`), coletores `pgxpool`/SSE, imagem `distroless` com `-healthcheck` nativo, Caddy com HTTPS automático e SSE sem buffer/compressão, e backups `pg_dump -Fc` verificados por `pg_restore --list`. |

---

## Funcionalidades de Destaque

- **Pedidos e Máquina de Estados:** Transições validadas (`novo → confirmado → em_preparo → pronto → saiu_para_entrega → entregue/retirado`, ou `cancelado` com escolha explícita entre estorno de estoque e registro de perda), snapshots imutáveis de preço/custo em `order_items`, deduplicação via `Idempotency-Key` e worker de expiração TTL Pix (15 min).
- **Estoque Híbrido e Fichas Técnicas:** Insumos em milésimos inteiros (`g`, `ml`, `un`), custo médio ponderado atualizado em compras, fichas técnicas com simulador de margem, `production_batches` atômicos e livro-razão imutável (`stock_movements`).
- **Segurança e LGPD:** Hash de senha `argon2id`, JWT access de 15 min + refresh token rotativo com detecção de reuso, RBAC fail-closed por `operationId` (`admin`, `atendente`, `cozinha`, `entregador`), rate limiting por grupo de rotas, webhook Pix HMAC-SHA256 sobre bytes brutos e anonimização LGPD de clientes.
- **Qualidade e CI/CD:** Testes com `-race`, integração e concorrência com Testcontainers PostgreSQL, gate rígido de **cobertura ≥ 70% em `internal/service`** no CI, testes Vitest (Desktop e Web), testes E2E Playwright, publicação de imagens no GHCR e releases multiplataforma Wails (Linux, Windows, macOS).

---

## Como Rodar Localmente (`make dev`)

### Pré-requisitos
- **Go** `1.27+`
- **Node.js** `24+` (loja Nuxt exige Node ≥ 22; frontend Desktop usa Node 20+)
- **Docker** e **Docker Compose v2**
- **Make** (e **Wails v2 CLI** caso deseje abrir a janela desktop nativa)

### Subindo Tudo em Um Comando
```bash
# 1. Copie as variáveis de ambiente locais
cp .env.example .env

# 2. (Opcional) Instale as ferramentas CLI Go e os Git hooks locais
make tools
make setup-hooks

# 3. Instale as dependências dos frontends (primeira execução)
(cd web && npm ci)
(cd desktop/frontend && npm ci)

# 4. Sobe PostgreSQL + API Go (:8080) + Loja Nuxt (:3000) simultaneamente
make dev
```

Em um segundo terminal, abra o app Desktop nativo (Wails v2):
```bash
make dev-desktop
```

### Comandos Úteis de Validação
```bash
make test-coverage     # Suíte completa da API (-race + Testcontainers) + gate ≥ 70% em services
make lint              # golangci-lint, go vet, sqlc vet
make lint-openapi      # Validação do contrato OpenAPI 3 com Redocly
make generate          # Regenera código Go (sqlc + oapi-codegen)
make test-desktop      # Testes Go (-race) + Vitest do app Desktop
make test-web          # Testes unitários Vitest da loja Nuxt
make test-web-e2e      # Testes E2E Playwright (compra completa + Pix)
make docker-build-api  # Build da imagem Distroless da API
make docker-build-web  # Build da imagem SSR da loja Nuxt
make help              # Lista todos os alvos disponíveis
```

Para deploy em produção com HTTPS (Caddy), monitoramento Prometheus e rotina de backup/restore do PostgreSQL, consulte **[docs/deployment.md](./docs/deployment.md)**.

---

## Estrutura do Monorepo

```text
artisan-store/
├── api/                    # API Central Go (chi, sqlc, pgx, goose, SSE, Prometheus, Dockerfile Distroless)
├── desktop/                # App Desktop da Equipe (backend Go Wails v2 + frontend Vue 3 / Pinia / Tailwind)
├── web/                    # Loja Online Pública (Nuxt 3 SSR, Pinia, E2E Playwright, Dockerfile)
├── docs/
│   ├── api/openapi.yaml    # Contrato único OpenAPI 3 (Spec-First)
│   ├── adr/                # Architecture Decision Records (ADR-001 .. ADR-006)
│   ├── diagrams/           # Diagramas Mermaid nativos do GitHub (C4, ER e Sequência)
│   ├── assets/             # Screenshots automatizados de portfólio
│   ├── architecture.md     # Visão geral da arquitetura
│   └── deployment.md       # Runbook de produção, observabilidade e backups
├── deploy/                 # Caddyfile, Prometheus, scripts de backup/restore Postgres e timers systemd
├── scripts/                # Script unificado make dev, gate de cobertura e gerador de screenshots
├── docker-compose.yml      # Postgres local de desenvolvimento (+ profile opcional MinIO S3)
├── docker-compose.prod.yml # Stack de produção (Postgres + API + Web + Caddy HTTPS + Monitoring/Backup)
├── Makefile                # Atalhos de desenvolvimento e operação
└── .github/workflows/      # CI, Release (GHCR + instaladores Wails) e Deploy manual via SSH
```

---

## Possíveis Evoluções

A arquitetura já deixa pontos de extensão claros para evoluções futuras além da v1:

1. **Modo Offline no Desktop (SQLite + Sync):** Cache local do catálogo e fila offline de pedidos de balcão em SQLite durante quedas de internet, com reconciliação automática via `Idempotency-Key` e política de conflitos ao reconectar.
2. **Suporte Multi-Loja / Multi-Tenant:** Inclusão de escopo por `tenant_id` (com políticas de Row-Level Security no PostgreSQL), domínios/identidade visual por loja e substituição do broker SSE em memória por Redis Pub/Sub ou PostgreSQL `LISTEN/NOTIFY`.
3. **App Dedicado do Entregador com GPS em Tempo Real:** Aplicativo mobile/PWA leve para entregadores com telemetria bidirecional via **WebSocket** (mantendo SSE para o fluxo unidirecional do painel de pedidos e KDS, conforme previsto na ADR-001).
4. **Integração Oficial com WhatsApp Cloud API:** Disparo automatizado de notificações opt-in de mudança de status (`confirmado`, `pronto`, `saiu_para_entrega`) por um worker assíncrono (padrão outbox) consumindo o mesmo pipeline de eventos de domínio do SSE.

---

## Licença

MIT — consulte [docs/api/openapi.yaml](./docs/api/openapi.yaml) e os metadados do repositório.
