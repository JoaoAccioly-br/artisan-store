# ADR-006: Observabilidade Prometheus, Sondas `/healthz` + `/readyz` e Deploy Single-VPS com Caddy

- **Status:** Aceito
- **Data:** 2026-12-02

## Contexto

Com a conclusão da API (Fases 1–6), do app Desktop Wails (Fase 7) e da loja online Nuxt (Fase 8), o sistema precisa de empacotamento seguro para produção, HTTPS automático, métricas operacionais e de negócio, verificações de prontidão para deploys sem queda, rotina de backup lógico do PostgreSQL e pipeline de release reproduzível para imagens Docker e instaladores desktop.

## Decisão

1. **Observabilidade com registro Prometheus isolado (`api/internal/platform/metrics`)**:
   - Criar um `prometheus.Registry` privado (sem mutar `prometheus.DefaultRegisterer`), expondo métricas HTTP (`artisan_http_*`), runtime Go, estatísticas sob demanda de `pgxpool` (`artisan_db_pool_*`), métricas SSE (`artisan_sse_*`) e contadores de domínio (`orders_created`, `order_status_updates`, `reservations_expired`, `stock_low_alerts`, `pix_webhooks`).
   - Rotular requisições HTTP usando `chi.RouteContext(r.Context()).RoutePattern()` com fallback `"unmatched"` para impedir explosão de cardinalidade causada por UUIDs ou scans 404.
   - Servir `GET /metrics` no roteador principal (isento de rate limit), protegido opcionalmente por `METRICS_AUTH_TOKEN` (comparação em tempo constante) e bloqueado publicamente com `404` no Caddy.
2. **Separação entre `/healthz` (liveness retrocompatível) e `/readyz` (readiness com drain)**:
   - Manter `GET /healthz` retrocompatível no contrato OpenAPI e adicionar `GET /readyz`, que passa a retornar `503` imediatamente ao receber `SIGTERM`/`SIGINT` (`draining: true`) ou em caso de falha no `Ping` do PostgreSQL.
3. **Empacotamento mínimo e deploy Single-VPS (`docker-compose.prod.yml` + Caddy)**:
   - API empacotada em `gcr.io/distroless/static-debian12:nonroot` com flag nativa `/app/server -healthcheck` (eliminando `curl`/`wget`/shell da imagem final) e `AUTO_MIGRATE=true` no boot single-instance.
   - Loja Nuxt em `node:24-alpine` não-root (`NUXT_API_BASE_INTERNAL=http://api:8080`).
   - **Caddy 2** com HTTPS automático via ACME em subdomínios separados (`WEB_DOMAIN` e `API_DOMAIN`), mantendo a rota SSE `/api/v1/admin/orders/stream` sem compressão (`encode`) e com `flush_interval -1`.
   - PostgreSQL 16 isolado em rede interna Docker (`sslmode=prefer` interno; `sslmode=require` documentado para banco gerenciado externo) com backups `pg_dump -Fc` verificados por `pg_restore --list`, escritos em POSIX `sh` para funcionar tanto no profile `backup` (Alpine) quanto em timers `systemd` no host.
4. **CI/CD completo**:
   - Gate rígido de cobertura `>= 70%` em `api/internal/service` (`scripts/check-api-coverage.sh`) e build de verificação dos Dockerfiles no `ci.yml`.
   - Workflow `release.yml` por tag `v*` publicando imagens no GHCR e instaladores Wails (Linux, Windows NSIS, macOS universal) com `SHA256SUMS.txt` no GitHub Releases, além de `deploy.yml` manual via SSH com backup pré-deploy.

## Consequências

- **Positivas:**
  - Stack de produção autocontida, reproduzível em qualquer VPS Linux, sem vendor lock-in e com TLS automático.
  - Superfície de ataque reduzida (imagem Distroless sem shell, `/metrics` fora da internet pública, Postgres não exposto no host, permissões `0700`/`0600` em backups).
  - SSE garantidamente sem buffering no proxy reverso e no middleware de métricas (`http.ResponseController` preservado).
- **Negativas / Trade-offs:**
  - `AUTO_MIGRATE=true` assume uma única réplica da API; escalar horizontalmente no futuro exigirá migrar para job dedicado de migration pré-deploy e substituir o broker SSE em memória por Redis Pub/Sub ou PostgreSQL `LISTEN/NOTIFY`.
  - A visualização de dashboards no Prometheus local depende de túnel SSH (`127.0.0.1:9090`) ou adição posterior de Grafana/Alertmanager.
