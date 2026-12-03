# Entity-Relationship (ER) Diagram

> Complete relational schema derived from `api/db/migrations/00001_init.sql` through `00006_deliveries_customers_payments.sql` (**21 domain tables**, plus the `system_metadata` bootstrap table in `00001_init.sql`).
>
> **Modeling conventions (ADR-003 & ADR-004):**
> - All primary keys are application-generated **UUIDv7** (`id UUID PK`) for chronological B-Tree index locality.
> - Monetary values use integer **cents** (`BIGINT *_cents`) or **micro-cents** (`avg_cost_micro_cents`, `10^-6` cent) — zero floating-point drift.
> - Raw material quantities use integer **milli-units** (`BIGINT *_milli`, `10^-3` of `g`, `ml`, or `un`).
> - Stock invariants are enforced at the database level via `CHECK (current_stock >= reserved_stock)` and `CHECK (current_stock_milli >= reserved_stock_milli)`.

```mermaid
erDiagram
    users {
        uuid id PK
        text name
        text email UK
        text password_hash
        text role "admin|atendente|cozinha|entregador"
        boolean active
        timestamptz created_at
    }

    refresh_tokens {
        uuid id PK
        uuid user_id FK
        uuid family_id
        text token_hash UK
        timestamptz expires_at
        timestamptz revoked_at
        uuid replaced_by_id FK
    }

    store_settings {
        uuid id PK
        boolean singleton_key UK "CHECK (singleton_key = TRUE)"
        text store_name
        jsonb opening_hours
        text_array accepted_payment_methods
        text manual_status "auto|open|closed"
        int pix_reservation_ttl_minutes
        boolean auto_hide_out_of_stock
    }

    categories {
        uuid id PK
        text name
        text slug UK
        int sort_order
        boolean active
    }

    products {
        uuid id PK
        uuid category_id FK
        text name
        text slug UK
        text service_type "pronta_entrega|sob_encomenda"
        int prep_time_minutes
        boolean active
        boolean available_online
        boolean featured
    }

    product_variants {
        uuid id PK
        uuid product_id FK
        text name
        text sku UK
        bigint price_cents
        int current_stock
        int reserved_stock
        int min_stock
        boolean active
    }

    suppliers {
        uuid id PK
        text name
        text contact_name
        text phone
        text email
        boolean active
    }

    materials {
        uuid id PK
        uuid supplier_id FK
        text name UK
        text base_unit "g|ml|un"
        bigint current_stock_milli
        bigint reserved_stock_milli
        bigint min_stock_milli
        bigint avg_cost_micro_cents
        boolean active
    }

    recipes {
        uuid id PK
        uuid product_variant_id FK,UK
        int yield_units
        text notes
    }

    recipe_items {
        uuid id PK
        uuid recipe_id FK
        uuid material_id FK
        bigint quantity_milli
        int sort_order
    }

    production_batches {
        uuid id PK
        uuid product_variant_id FK
        int quantity_produced
        bigint total_material_cost_cents
        uuid produced_by FK
        timestamptz created_at
    }

    stock_movements {
        uuid id PK
        text target_type "material|product_variant"
        uuid target_id
        text movement_type
        bigint quantity_delta
        bigint balance_after
        bigint unit_cost_cents
        bigint total_cost_cents
        uuid order_id FK
        uuid production_batch_id FK
        uuid created_by FK
        timestamptz created_at
    }

    customers {
        uuid id PK
        text name
        text phone
        text email
        timestamptz anonymized_at "LGPD soft-anonymization"
    }

    customer_addresses {
        uuid id PK
        uuid customer_id FK
        text street
        text number
        text neighborhood
        text city
        text state
        text zip_code
        boolean is_default
    }

    delivery_zones {
        uuid id PK
        text neighborhood
        text cep_start
        text cep_end
        bigint fee_cents
        int estimated_minutes
        boolean active
    }

    orders {
        uuid id PK
        bigserial order_number UK
        text public_token
        uuid customer_id FK
        text origin "web|balcao|telefone|whatsapp"
        text order_type "entrega|retirada"
        text status "novo..entregue|retirado|cancelado"
        bigint subtotal_cents
        bigint delivery_fee_cents
        bigint discount_cents
        bigint total_cents
        text payment_method
        text payment_status
        timestamptz reservation_expires_at
        uuid created_by FK
    }

    order_items {
        uuid id PK
        uuid order_id FK
        uuid product_id FK
        uuid product_variant_id FK
        text product_name_snapshot
        text variant_name_snapshot
        text service_type_snapshot "pronta_entrega|sob_encomenda"
        bigint price_snapshot_cents
        bigint unit_cost_snapshot_cents
        int quantity
    }

    order_stock_reservations {
        uuid id PK
        uuid order_id FK
        text target_type "material|product_variant"
        uuid target_id
        bigint quantity
        text status "reserved|committed|released|restocked|loss"
    }

    order_idempotency_keys {
        text idempotency_key PK
        text request_hash
        uuid order_id FK
        timestamptz expires_at
    }

    deliveries {
        uuid id PK
        uuid order_id FK,UK
        uuid driver_id FK
        uuid delivery_zone_id FK
        jsonb address_snapshot
        text status "pendente|atribuida|em_rota|entregue|falhou"
        bigint fee_cents
    }

    payments {
        uuid id PK
        uuid order_id FK
        text provider "fake|pix|manual"
        text method
        text status "pendente|pago|expirado|estornado"
        bigint amount_cents
        text txid UK
        timestamptz expires_at
        timestamptz paid_at
    }

    users ||--o{ refresh_tokens : "owns sessions"
    refresh_tokens |o--o| refresh_tokens : "rotates to"

    categories ||--o{ products : "groups"
    products ||--|{ product_variants : "has variants"
    product_variants ||--o| recipes : "defined by BOM"
    recipes ||--|{ recipe_items : "requires"
    materials ||--o{ recipe_items : "consumed in"
    suppliers |o--o{ materials : "supplies"

    product_variants ||--o{ production_batches : "replenished by"
    users ||--o{ production_batches : "produced by"

    orders |o--o{ stock_movements : "audits"
    production_batches |o--o{ stock_movements : "audits"
    users |o--o{ stock_movements : "created by (nullable=System)"

    customers ||--o{ customer_addresses : "has addresses"
    customers |o--o{ orders : "places"
    users |o--o{ orders : "created by (POS)"

    orders ||--|{ order_items : "snapshots"
    products ||--o{ order_items : "referenced by"
    product_variants ||--o{ order_items : "referenced by"
    orders ||--o{ order_stock_reservations : "locks stock"
    orders ||--o{ order_idempotency_keys : "deduplicates"

    orders ||--o| deliveries : "fulfilled by"
    users |o--o{ deliveries : "assigned driver"
    delivery_zones |o--o{ deliveries : "priced by"
    orders ||--o{ payments : "settled via"
```

## Key Integrity Constraints

- **Singleton Configuration**: `store_settings.singleton_key` enforces a single configuration row at the database level (`UNIQUE CHECK (singleton_key = TRUE)`).
- **Immutable Order Snapshots**: `order_items` freezes `product_name_snapshot`, `variant_name_snapshot`, `price_snapshot_cents`, and `unit_cost_snapshot_cents` at purchase time so future catalog or ingredient cost changes never distort historical gross-margin reports.
- **Polymorphic Stock Ledger**: `stock_movements` and `order_stock_reservations` track both `material` (`sob_encomenda` / production consumption) and `product_variant` (`pronta_entrega`) targets with `balance_after >= 0` and nullable `created_by` for automated webhook/worker movements.
- **LGPD Soft-Anonymization**: Partial unique indexes on `customers` (`WHERE anonymized_at IS NULL`) allow anonymizing personal data while preserving historical orders and allowing a re-registering phone/email later.
