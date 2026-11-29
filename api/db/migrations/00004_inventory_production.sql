-- +goose Up
CREATE TABLE suppliers (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    contact_name TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_suppliers_active_name ON suppliers (active, name);

CREATE TABLE materials (
    id UUID PRIMARY KEY,
    supplier_id UUID REFERENCES suppliers(id) ON DELETE RESTRICT,
    name TEXT NOT NULL,
    base_unit TEXT NOT NULL CHECK (base_unit IN ('g', 'ml', 'un')),
    current_stock_milli BIGINT NOT NULL DEFAULT 0 CHECK (current_stock_milli >= 0),
    reserved_stock_milli BIGINT NOT NULL DEFAULT 0 CHECK (reserved_stock_milli >= 0),
    min_stock_milli BIGINT NOT NULL DEFAULT 0 CHECK (min_stock_milli >= 0),
    avg_cost_micro_cents BIGINT NOT NULL DEFAULT 0 CHECK (avg_cost_micro_cents >= 0),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_materials_stock_balance CHECK (current_stock_milli >= reserved_stock_milli)
);

CREATE UNIQUE INDEX idx_materials_name_lower ON materials (LOWER(name));
CREATE INDEX idx_materials_supplier_id ON materials (supplier_id);
CREATE INDEX idx_materials_low_stock
    ON materials ((current_stock_milli - reserved_stock_milli), name)
    WHERE active = TRUE AND (current_stock_milli - reserved_stock_milli) <= min_stock_milli;

CREATE TABLE recipes (
    id UUID PRIMARY KEY,
    product_variant_id UUID NOT NULL UNIQUE REFERENCES product_variants(id) ON DELETE CASCADE,
    yield_units INTEGER NOT NULL CHECK (yield_units > 0),
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE recipe_items (
    id UUID PRIMARY KEY,
    recipe_id UUID NOT NULL REFERENCES recipes(id) ON DELETE CASCADE,
    material_id UUID NOT NULL REFERENCES materials(id) ON DELETE RESTRICT,
    quantity_milli BIGINT NOT NULL CHECK (quantity_milli > 0),
    sort_order INTEGER NOT NULL DEFAULT 0,
    UNIQUE (recipe_id, material_id)
);

CREATE INDEX idx_recipe_items_recipe_sort ON recipe_items (recipe_id, sort_order, id);
CREATE INDEX idx_recipe_items_material_id ON recipe_items (material_id);

CREATE TABLE production_batches (
    id UUID PRIMARY KEY,
    product_variant_id UUID NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    quantity_produced INTEGER NOT NULL CHECK (quantity_produced > 0),
    total_material_cost_cents BIGINT NOT NULL DEFAULT 0 CHECK (total_material_cost_cents >= 0),
    notes TEXT NOT NULL DEFAULT '',
    produced_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_production_batches_variant_created ON production_batches (product_variant_id, created_at DESC, id DESC);
CREATE INDEX idx_production_batches_created_at ON production_batches (created_at DESC, id DESC);
CREATE INDEX idx_production_batches_produced_by ON production_batches (produced_by);

CREATE TABLE stock_movements (
    id UUID PRIMARY KEY,
    target_type TEXT NOT NULL CHECK (target_type IN ('material', 'product_variant')),
    target_id UUID NOT NULL,
    movement_type TEXT NOT NULL CHECK (
        movement_type IN (
            'entrada_compra',
            'saida_producao',
            'entrada_producao',
            'saida_pedido',
            'estorno_cancelamento',
            'ajuste',
            'perda'
        )
    ),
    quantity_delta BIGINT NOT NULL CHECK (quantity_delta <> 0),
    balance_after BIGINT NOT NULL CHECK (balance_after >= 0),
    unit_cost_cents BIGINT CHECK (unit_cost_cents >= 0),
    total_cost_cents BIGINT CHECK (total_cost_cents >= 0),
    reason TEXT NOT NULL DEFAULT '',
    order_id UUID,
    production_batch_id UUID REFERENCES production_batches(id) ON DELETE RESTRICT,
    created_by UUID REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_stock_movements_created_at ON stock_movements (created_at DESC, id DESC);
CREATE INDEX idx_stock_movements_target_created ON stock_movements (target_type, target_id, created_at DESC, id DESC);
CREATE INDEX idx_stock_movements_target_id_created ON stock_movements (target_id, created_at DESC, id DESC);
CREATE INDEX idx_stock_movements_type_created ON stock_movements (movement_type, created_at DESC, id DESC);
CREATE INDEX idx_stock_movements_batch_id ON stock_movements (production_batch_id) WHERE production_batch_id IS NOT NULL;
CREATE INDEX idx_stock_movements_order_id ON stock_movements (order_id) WHERE order_id IS NOT NULL;
CREATE INDEX idx_stock_movements_created_by ON stock_movements (created_by) WHERE created_by IS NOT NULL;

-- Índices complementares para tabelas das Fases 2 e 3 usados pelos alertas de estoque e limpeza de sessões.
CREATE INDEX idx_product_variants_low_stock
    ON product_variants ((current_stock - reserved_stock), product_id, name)
    WHERE active = TRUE AND (current_stock - reserved_stock) <= min_stock;
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens (expires_at);
CREATE INDEX idx_refresh_tokens_replaced_by_id ON refresh_tokens (replaced_by_id) WHERE replaced_by_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_refresh_tokens_replaced_by_id;
DROP INDEX IF EXISTS idx_refresh_tokens_expires_at;
DROP INDEX IF EXISTS idx_product_variants_low_stock;
DROP TABLE IF EXISTS stock_movements;
DROP TABLE IF EXISTS production_batches;
DROP TABLE IF EXISTS recipe_items;
DROP TABLE IF EXISTS recipes;
DROP TABLE IF EXISTS materials;
DROP TABLE IF EXISTS suppliers;
