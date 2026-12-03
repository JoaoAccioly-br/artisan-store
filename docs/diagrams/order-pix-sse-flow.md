# Sequence Diagram — Idempotent Pix Checkout, Stock TTL & Real-Time SSE

> End-to-end flow illustrating how Artisan Store prevents double-charging, eliminates stock overselling under concurrency, and pushes live order updates to the Wails v2 Desktop Kanban.

```mermaid
sequenceDiagram
    autonumber
    participant Web as Online Store (Nuxt 3)
    participant API as Central Go API (chi)
    participant DB as PostgreSQL 16
    participant Pix as Pix Payment Gateway
    participant Worker as Reservation Worker
    participant WailsGo as Desktop Go SSE Bridge
    participant Vue as Desktop Vue Kanban

    Note over Web,DB: 1. Idempotent Checkout & Canonical Pessimistic Locking (ADR-004)
    Web->>API: POST /api/v1/public/orders (Idempotency-Key + cart)
    API->>DB: BEGIN TX
    API->>DB: Check order_idempotency_keys (replay same response if key+hash match, 409 if hash differs)
    API->>DB: Lock in canonical order: products -> product_variants (id ASC) -> recipes -> materials (id ASC)
    API->>DB: Verify available stock >= qty, increment reserved_stock, insert order (status=novo, TTL=15m) + order_items snapshots
    API->>Pix: Create Pix charge (amount_cents, expiration)
    Pix-->>API: txid + BR Code QR payload
    API->>DB: Insert payment (status=pendente) + order_idempotency_keys
    API->>DB: COMMIT TX
    API-->>WailsGo: SSE event: order.created
    WailsGo-->>Vue: runtime.EventsEmit("order.created") -> card appears in Kanban + alert sound
    API-->>Web: 201 Created (order_number, public_token, Pix QR Code + countdown)

    alt Customer pays within 15 minutes
        Note over Pix,Vue: 2a. Authenticated Pix Webhook Confirmation
        Pix->>API: POST /api/v1/public/payments/pix/webhook (X-Webhook-Signature)
        API->>API: Verify HMAC-SHA256 over raw body bytes
        API->>DB: BEGIN TX -> Lock payment & order -> Deduct current_stock & reserved_stock -> Insert stock_movements (created_by=NULL)
        API->>DB: Update payment=pago, order=confirmado -> COMMIT TX
        API-->>WailsGo: SSE event: order.updated (status=confirmado) + stock.low (if threshold reached)
        WailsGo-->>Vue: runtime.EventsEmit -> card moves to Confirmed
        API-->>Pix: 200 OK (idempotent on duplicate webhook delivery)
    else Reservation TTL expires unpaid
        Note over Worker,Vue: 2b. Automatic TTL Expiration Worker
        Worker->>DB: Tick (every 30s) -> Find orders WHERE status='novo' AND reservation_expires_at <= NOW()
        Worker->>DB: BEGIN TX -> Lock order & targets in canonical order -> Release reserved_stock -> Mark order=cancelado, payment=expirado -> COMMIT TX
        Worker-->>WailsGo: SSE event: order.expired
        WailsGo-->>Vue: runtime.EventsEmit("order.expired") -> card moves to Cancelled
    end
```

## Concurrency & Resilience Guarantees

1. **Zero Deadlocks**: Both checkout, production batch creation, webhook confirmation, and the TTL expiration worker acquire row locks in the exact same order (`products → product_variants (id ASC) → recipes → materials (id ASC)`).
2. **Idempotency Everywhere**: Retrying a checkout request with the same `Idempotency-Key` returns the original order instead of duplicating reservations; duplicate Pix webhooks are safely acknowledged without double-deducting inventory.
3. **Unbuffered SSE Delivery**: Caddy proxies `/api/v1/admin/orders/stream` with `flush_interval -1` and without `encode` compression, while the Wails Go bridge reconnects with exponential backoff and emits typed events into Vue.
