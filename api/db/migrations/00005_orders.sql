-- +goose Up
CREATE TABLE orders (
    id UUID PRIMARY KEY,
    order_number BIGSERIAL NOT NULL UNIQUE,
    public_token TEXT NOT NULL,
    customer_id UUID,
    customer_name TEXT NOT NULL,
    customer_phone TEXT NOT NULL DEFAULT '',
    customer_email TEXT NOT NULL DEFAULT '',
    delivery_address JSONB,
    origin TEXT NOT NULL CHECK (origin IN ('web', 'balcao', 'telefone', 'whatsapp')),
    order_type TEXT NOT NULL CHECK (order_type IN ('entrega', 'retirada')),
    status TEXT NOT NULL CHECK (
        status IN (
            'novo',
            'confirmado',
            'em_preparo',
            'pronto',
            'saiu_para_entrega',
            'entregue',
            'retirado',
            'cancelado'
        )
    ),
    subtotal_cents BIGINT NOT NULL CHECK (subtotal_cents >= 0),
    delivery_fee_cents BIGINT NOT NULL DEFAULT 0 CHECK (delivery_fee_cents >= 0),
    discount_cents BIGINT NOT NULL DEFAULT 0 CHECK (discount_cents >= 0),
    total_cents BIGINT NOT NULL CHECK (total_cents >= 0),
    payment_method TEXT NOT NULL CHECK (
        payment_method IN ('pix_online', 'cartao_entrega', 'dinheiro_entrega', 'pagamento_retirada')
    ),
    change_for_cents BIGINT CHECK (change_for_cents IS NULL OR change_for_cents >= 0),
    payment_status TEXT NOT NULL CHECK (
        payment_status IN ('pendente', 'pago', 'reembolsado', 'expirado')
    ),
    notes TEXT NOT NULL DEFAULT '',
    cancellation_reason TEXT NOT NULL DEFAULT '',
    scheduled_for TIMESTAMPTZ,
    reservation_expires_at TIMESTAMPTZ,
    created_by UUID REFERENCES users(id) ON DELETE RESTRICT,
    confirmed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_orders_total_balance CHECK (total_cents = subtotal_cents + delivery_fee_cents - discount_cents),
    CONSTRAINT chk_orders_change_for CHECK (change_for_cents IS NULL OR change_for_cents >= total_cents)
);

CREATE INDEX idx_orders_status_created ON orders (status, created_at DESC, id DESC);
CREATE INDEX idx_orders_customer_id ON orders (customer_id) WHERE customer_id IS NOT NULL;
CREATE INDEX idx_orders_status_reservation_expires
    ON orders (status, reservation_expires_at)
    WHERE status = 'novo' AND reservation_expires_at IS NOT NULL;
CREATE INDEX idx_orders_created_at ON orders (created_at DESC, id DESC);
CREATE INDEX idx_orders_origin_created ON orders (origin, created_at DESC, id DESC);
CREATE INDEX idx_orders_payment_method_status ON orders (payment_method, payment_status, created_at DESC, id DESC);

CREATE TABLE order_items (
    id UUID PRIMARY KEY,
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    product_variant_id UUID NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    product_name_snapshot TEXT NOT NULL,
    variant_name_snapshot TEXT NOT NULL,
    service_type_snapshot TEXT NOT NULL CHECK (service_type_snapshot IN ('pronta_entrega', 'sob_encomenda')),
    price_snapshot_cents BIGINT NOT NULL CHECK (price_snapshot_cents >= 0),
    unit_cost_snapshot_cents BIGINT NOT NULL CHECK (unit_cost_snapshot_cents >= 0),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_order_items_order_id ON order_items (order_id, created_at ASC, id ASC);
CREATE INDEX idx_order_items_variant_id ON order_items (product_variant_id);

CREATE TABLE order_stock_reservations (
    id UUID PRIMARY KEY,
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    target_type TEXT NOT NULL CHECK (target_type IN ('material', 'product_variant')),
    target_id UUID NOT NULL,
    quantity BIGINT NOT NULL CHECK (quantity > 0),
    status TEXT NOT NULL DEFAULT 'reserved' CHECK (
        status IN ('reserved', 'committed', 'released', 'restocked', 'loss')
    ),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (order_id, target_type, target_id)
);

CREATE INDEX idx_order_stock_reservations_order_id ON order_stock_reservations (order_id);
CREATE INDEX idx_order_stock_reservations_active_target
    ON order_stock_reservations (target_type, target_id)
    WHERE status = 'reserved';

CREATE TABLE order_idempotency_keys (
    idempotency_key TEXT PRIMARY KEY,
    request_hash TEXT NOT NULL,
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_order_idempotency_keys_expires_at ON order_idempotency_keys (expires_at);
CREATE INDEX idx_order_idempotency_keys_order_id ON order_idempotency_keys (order_id);

ALTER TABLE stock_movements
    ADD CONSTRAINT fk_stock_movements_order_id
    FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE RESTRICT;

-- +goose Down
ALTER TABLE stock_movements DROP CONSTRAINT IF EXISTS fk_stock_movements_order_id;
DROP TABLE IF EXISTS order_idempotency_keys;
DROP TABLE IF EXISTS order_stock_reservations;
DROP TABLE IF EXISTS order_items;
DROP TABLE IF EXISTS orders;
