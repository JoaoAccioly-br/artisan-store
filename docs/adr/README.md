# Architecture Decision Records (ADRs)

Índice de decisões arquiteturais relevantes do projeto Doceria.

| ID | Título | Status | Data |
|---|---|---|---|
| [ADR-001](./ADR-001-client-server-architecture-and-wails-v2.md) | Arquitetura cliente-servidor com API central e Wails v2 (ponte SSE em Go) | Aceito | 2026-11-15 |
| [ADR-002](./ADR-002-sqlc-pgx-over-orm.md) | Acesso a dados com `sqlc` + `pgx` em vez de ORM | Aceito | 2026-11-15 |
| [ADR-003](./ADR-003-uuidv7-and-order-number.md) | Chaves primárias `UUIDv7` + `order_number` sequencial em pedidos | Aceito | 2026-11-15 |
| [ADR-004](./ADR-004-hybrid-inventory-and-ttl-reservation.md) | Modelo híbrido de estoque, lotes de produção e reserva com TTL | Aceito | 2026-11-15 |
| [ADR-005](./ADR-005-openapi-spec-first-and-offset-pagination.md) | Contrato OpenAPI Spec-First e paginação `limit/offset` | Aceito | 2026-11-15 |
| [ADR-006](./ADR-006-observability-and-single-vps-deployment.md) | Observabilidade Prometheus, sondas `/healthz` + `/readyz` e deploy Single-VPS com Caddy | Aceito | 2026-12-02 |
