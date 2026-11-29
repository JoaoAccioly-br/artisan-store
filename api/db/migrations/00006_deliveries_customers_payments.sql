-- +goose Up
CREATE TABLE customers (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    phone TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    anonymized_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_customers_phone_unique
    ON customers ((regexp_replace(phone, '[^0-9]+', '', 'g')))
    WHERE regexp_replace(phone, '[^0-9]+', '', 'g') <> '' AND anonymized_at IS NULL;
CREATE UNIQUE INDEX idx_customers_email_lower
    ON customers (LOWER(email))
    WHERE email <> '' AND anonymized_at IS NULL;
CREATE INDEX idx_customers_name ON customers (name, id);

CREATE TABLE customer_addresses (
    id UUID PRIMARY KEY,
    customer_id UUID NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    street TEXT NOT NULL,
    number TEXT NOT NULL,
    complement TEXT NOT NULL DEFAULT '',
    neighborhood TEXT NOT NULL,
    city TEXT NOT NULL,
    state TEXT NOT NULL CHECK (char_length(state) = 2),
    zip_code TEXT NOT NULL CHECK (zip_code ~ '^[0-9]{8}$'),
    reference TEXT NOT NULL DEFAULT '',
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_customer_addresses_customer_id
    ON customer_addresses (customer_id, is_default DESC, created_at DESC);
CREATE UNIQUE INDEX idx_customer_addresses_one_default
    ON customer_addresses (customer_id)
    WHERE is_default = TRUE;

CREATE TABLE delivery_zones (
    id UUID PRIMARY KEY,
    neighborhood TEXT NOT NULL,
    cep_start TEXT NOT NULL DEFAULT '',
    cep_end TEXT NOT NULL DEFAULT '',
    fee_cents BIGINT NOT NULL CHECK (fee_cents >= 0),
    estimated_minutes INTEGER NOT NULL CHECK (estimated_minutes > 0),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_delivery_zones_cep_range CHECK (
        (cep_start = '' AND cep_end = '') OR
        (cep_start ~ '^[0-9]{8}$' AND cep_end ~ '^[0-9]{8}$' AND cep_start <= cep_end)
    )
);

CREATE INDEX idx_delivery_zones_active_cep ON delivery_zones (active, cep_start, cep_end);
CREATE INDEX idx_delivery_zones_neighborhood_lower ON delivery_zones (LOWER(neighborhood));

CREATE TABLE deliveries (
    id UUID PRIMARY KEY,
    order_id UUID NOT NULL UNIQUE REFERENCES orders(id) ON DELETE CASCADE,
    driver_id UUID REFERENCES users(id) ON DELETE RESTRICT,
    delivery_zone_id UUID REFERENCES delivery_zones(id) ON DELETE RESTRICT,
    address_snapshot JSONB NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pendente', 'atribuida', 'em_rota', 'entregue', 'falhou')),
    fee_cents BIGINT NOT NULL DEFAULT 0 CHECK (fee_cents >= 0),
    estimated_minutes INTEGER CHECK (estimated_minutes IS NULL OR estimated_minutes > 0),
    failure_reason TEXT NOT NULL DEFAULT '',
    dispatched_at TIMESTAMPTZ,
    delivered_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_deliveries_status_created ON deliveries (status, created_at DESC, id DESC);
CREATE INDEX idx_deliveries_driver_status ON deliveries (driver_id, status) WHERE driver_id IS NOT NULL;

CREATE TABLE payments (
    id UUID PRIMARY KEY,
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    provider TEXT NOT NULL CHECK (provider IN ('fake', 'pix', 'manual')),
    method TEXT NOT NULL CHECK (method IN ('pix_online', 'cartao_entrega', 'dinheiro_entrega', 'pagamento_retirada')),
    status TEXT NOT NULL CHECK (status IN ('pendente', 'pago', 'expirado', 'estornado')),
    amount_cents BIGINT NOT NULL CHECK (amount_cents >= 0),
    txid TEXT UNIQUE,
    external_ref TEXT,
    qr_code_payload TEXT NOT NULL DEFAULT '',
    expires_at TIMESTAMPTZ,
    paid_at TIMESTAMPTZ,
    refunded_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payments_order_id ON payments (order_id, created_at DESC);
CREATE INDEX idx_payments_status_expires
    ON payments (status, expires_at)
    WHERE status = 'pendente' AND expires_at IS NOT NULL;

ALTER TABLE orders
    ADD CONSTRAINT fk_orders_customer_id
    FOREIGN KEY (customer_id) REFERENCES customers(id) ON DELETE RESTRICT;

-- +goose Down
ALTER TABLE orders DROP CONSTRAINT IF EXISTS fk_orders_customer_id;
DROP TABLE IF EXISTS payments;
DROP TABLE IF EXISTS deliveries;
DROP TABLE IF EXISTS delivery_zones;
DROP TABLE IF EXISTS customer_addresses;
DROP TABLE IF EXISTS customers;
