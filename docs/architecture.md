# Arquitetura do Sistema

Este documento resume a arquitetura de alto nível do **Artisan Store** (*Doceria*). A especificação completa de domínio e o plano de fases estão em [ARQUITETURA.md](../ARQUITETURA.md).

## Diagramas (C4, ER e Fluxo Crítico)

Todos os diagramas em [`docs/diagrams/`](./diagrams/) são mantidos em **Mermaid nativo do GitHub**:

| Diagrama | Descrição | Arquivo |
|---|---|---|
| **C4 — Nível 1 (Contexto)** | Atores (clientes, administração, cozinha, entregadores) e sistemas externos (Gateway Pix, S3/R2, Let's Encrypt, impressora 80mm) | [c4-context.md](./diagrams/c4-context.md) |
| **C4 — Nível 2 (Contêineres)** | Topologia runtime completa: Caddy HTTPS, Loja Nuxt 3 SSR, App Desktop Wails v2 (ponte SSE + Keyring), API Go + chi, PostgreSQL 16, Prometheus e Backup | [c4-containers.md](./diagrams/c4-containers.md) |
| **Modelo Entidade-Relacionamento (ER)** | Todas as **21 tabelas** das migrations `00001`–`00006` com PKs `UUIDv7`, FKs, constraints de estoque não negativo e snapshots de pedido | [er-diagram.md](./diagrams/er-diagram.md) |
| **Fluxo Crítico (Sequência)** | Checkout idempotente → lock pessimista canônico → cobrança Pix (TTL 15m) → webhook HMAC / worker de expiração → SSE → Kanban Wails | [order-pix-sse-flow.md](./diagrams/order-pix-sse-flow.md) |

## Visão Rápida de Contêineres

```mermaid
flowchart TB
    Customer["Cliente (Navegador)"] -->|HTTPS| Caddy["Caddy 2 (HTTPS / Reverse Proxy)"]
    Staff["Funcionário (Loja / Cozinha / Entregador)"] --> Desktop["App Desktop (Wails v2 + Vue 3)"]

    Caddy -->|"WEB_DOMAIN"| Web["Loja Online (Nuxt 3 SSR)"]
    Caddy -->|"API_DOMAIN (SSE sem buffer)"| API["API Central (Go + chi)"]
    Desktop -->|"HTTPS REST + JWT / SSE"| Caddy
    Web -->|"SSR Interno HTTP"| API

    API -->|"pgx/v5 + sqlc"| DB[("PostgreSQL 16")]
    API -->|"Cobrança / Webhook HMAC"| Pix["Gateway Pix"]
    API -->|"Local Volume ou S3/R2"| Storage["Storage de Imagens"]
    Prom["Prometheus (Opcional)"] -.->|"/metrics interno"| API
```

## Decisões Arquiteturais (ADRs) e Operação

- **Índice de ADRs (`ADR-001` a `ADR-006`)**: [docs/adr/README.md](./adr/README.md)
- **Guia de Deploy, Observabilidade e Backup em Produção**: [docs/deployment.md](./deployment.md)
- **Contrato OpenAPI 3 (Spec-First)**: [docs/api/openapi.yaml](./api/openapi.yaml)
