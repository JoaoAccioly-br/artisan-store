-- name: CreateSupplier :one
INSERT INTO suppliers (id, name, contact_name, phone, email, notes, active)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetSupplierByID :one
SELECT * FROM suppliers
WHERE id = $1;

-- name: GetSupplierByIDForUpdate :one
SELECT * FROM suppliers
WHERE id = $1
FOR UPDATE;

-- name: CountSuppliersByFilter :one
SELECT COUNT(*) FROM suppliers
WHERE (sqlc.narg('active')::boolean IS NULL OR active = sqlc.narg('active')::boolean)
  AND (
      sqlc.narg('search')::text IS NULL
      OR name ILIKE '%' || sqlc.narg('search')::text || '%' ESCAPE '\'
      OR contact_name ILIKE '%' || sqlc.narg('search')::text || '%' ESCAPE '\'
  );

-- name: ListSuppliers :many
SELECT * FROM suppliers
WHERE (sqlc.narg('active')::boolean IS NULL OR active = sqlc.narg('active')::boolean)
  AND (
      sqlc.narg('search')::text IS NULL
      OR name ILIKE '%' || sqlc.narg('search')::text || '%' ESCAPE '\'
      OR contact_name ILIKE '%' || sqlc.narg('search')::text || '%' ESCAPE '\'
  )
ORDER BY name ASC, id ASC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: UpdateSupplier :one
UPDATE suppliers
SET
    name = $2,
    contact_name = $3,
    phone = $4,
    email = $5,
    notes = $6,
    active = $7,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteSupplier :execrows
DELETE FROM suppliers
WHERE id = $1;

-- name: CreateMaterial :one
INSERT INTO materials (
    id,
    supplier_id,
    name,
    base_unit,
    current_stock_milli,
    reserved_stock_milli,
    min_stock_milli,
    avg_cost_micro_cents,
    active
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetMaterialByID :one
SELECT * FROM materials
WHERE id = $1;

-- name: GetMaterialByIDForUpdate :one
SELECT * FROM materials
WHERE id = $1
FOR NO KEY UPDATE;

-- name: GetMaterialByIDForDelete :one
SELECT * FROM materials
WHERE id = $1
FOR UPDATE;

-- name: ListMaterialsByIDsForUpdate :many
SELECT * FROM materials
WHERE id = ANY(sqlc.arg('ids')::uuid[])
ORDER BY id ASC
FOR NO KEY UPDATE;

-- name: ListMaterialsByIDsForKeyShare :many
SELECT * FROM materials
WHERE id = ANY(sqlc.arg('ids')::uuid[])
ORDER BY id ASC
FOR KEY SHARE;

-- name: CountMaterialsByFilter :one
SELECT COUNT(*) FROM materials m
WHERE (sqlc.narg('active')::boolean IS NULL OR m.active = sqlc.narg('active')::boolean)
  AND (sqlc.narg('supplier_id')::uuid IS NULL OR m.supplier_id = sqlc.narg('supplier_id')::uuid)
  AND (
      sqlc.narg('low_stock_only')::boolean IS NULL
      OR sqlc.narg('low_stock_only')::boolean = FALSE
      OR (m.current_stock_milli - m.reserved_stock_milli) <= m.min_stock_milli
  )
  AND (
      sqlc.narg('search')::text IS NULL
      OR m.name ILIKE '%' || sqlc.narg('search')::text || '%' ESCAPE '\'
  );

-- name: ListMaterials :many
SELECT m.* FROM materials m
WHERE (sqlc.narg('active')::boolean IS NULL OR m.active = sqlc.narg('active')::boolean)
  AND (sqlc.narg('supplier_id')::uuid IS NULL OR m.supplier_id = sqlc.narg('supplier_id')::uuid)
  AND (
      sqlc.narg('low_stock_only')::boolean IS NULL
      OR sqlc.narg('low_stock_only')::boolean = FALSE
      OR (m.current_stock_milli - m.reserved_stock_milli) <= m.min_stock_milli
  )
  AND (
      sqlc.narg('search')::text IS NULL
      OR m.name ILIKE '%' || sqlc.narg('search')::text || '%' ESCAPE '\'
  )
ORDER BY m.name ASC, m.id ASC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: ListMaterialsByIDs :many
SELECT * FROM materials
WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: UpdateMaterial :one
UPDATE materials
SET
    supplier_id = $2,
    name = $3,
    min_stock_milli = $4,
    active = $5,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateMaterialStockAndCost :one
UPDATE materials
SET
    current_stock_milli = $2,
    avg_cost_micro_cents = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteMaterial :execrows
DELETE FROM materials
WHERE id = $1;

-- name: CountRecipeItemsByMaterial :one
SELECT COUNT(*) FROM recipe_items
WHERE material_id = $1;

-- name: ListLowStockMaterials :many
SELECT * FROM materials
WHERE active = TRUE
  AND (current_stock_milli - reserved_stock_milli) <= min_stock_milli
ORDER BY (current_stock_milli - reserved_stock_milli) ASC, name ASC
LIMIT 500;

-- name: ListLowStockVariants :many
SELECT
    pv.*,
    p.name AS product_name
FROM product_variants pv
JOIN products p ON p.id = pv.product_id
WHERE pv.active = TRUE
  AND p.active = TRUE
  AND p.service_type = 'pronta_entrega'
  AND (pv.current_stock - pv.reserved_stock) <= pv.min_stock
ORDER BY (pv.current_stock - pv.reserved_stock) ASC, p.name ASC, pv.name ASC
LIMIT 500;

-- name: GetProductVariantWithProductByIDForUpdate :one
SELECT
    pv.*,
    p.name AS product_name,
    p.service_type AS product_service_type,
    p.active AS product_active
FROM product_variants pv
JOIN products p ON p.id = pv.product_id
WHERE pv.id = $1
FOR UPDATE OF pv, p;

-- name: UpdateProductVariantCurrentStock :one
UPDATE product_variants
SET
    current_stock = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpsertRecipe :one
INSERT INTO recipes (id, product_variant_id, yield_units, notes)
VALUES ($1, $2, $3, $4)
ON CONFLICT (product_variant_id) DO UPDATE
SET
    yield_units = EXCLUDED.yield_units,
    notes = EXCLUDED.notes,
    updated_at = NOW()
RETURNING *;

-- name: DeleteRecipeItemsByRecipeID :exec
DELETE FROM recipe_items
WHERE recipe_id = $1;

-- name: CreateRecipeItem :one
INSERT INTO recipe_items (id, recipe_id, material_id, quantity_milli, sort_order)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetRecipeByVariantID :one
SELECT
    r.*,
    pv.name AS variant_name,
    pv.price_cents AS variant_price_cents,
    p.id AS product_id,
    p.name AS product_name
FROM recipes r
JOIN product_variants pv ON pv.id = r.product_variant_id
JOIN products p ON p.id = pv.product_id
WHERE r.product_variant_id = $1;

-- name: GetRecipeByVariantIDForUpdate :one
SELECT * FROM recipes
WHERE product_variant_id = $1
FOR UPDATE;

-- name: CountRecipes :one
SELECT COUNT(*) FROM recipes;

-- name: ListRecipes :many
SELECT
    r.*,
    pv.name AS variant_name,
    pv.price_cents AS variant_price_cents,
    p.id AS product_id,
    p.name AS product_name
FROM recipes r
JOIN product_variants pv ON pv.id = r.product_variant_id
JOIN products p ON p.id = pv.product_id
ORDER BY p.name ASC, pv.sort_order ASC, pv.name ASC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: ListRecipeItemsByRecipeIDs :many
SELECT
    ri.*,
    m.name AS material_name,
    m.base_unit AS material_base_unit,
    m.avg_cost_micro_cents AS material_avg_cost_micro_cents
FROM recipe_items ri
JOIN materials m ON m.id = ri.material_id
WHERE ri.recipe_id = ANY(sqlc.arg('recipe_ids')::uuid[])
ORDER BY ri.sort_order ASC, m.name ASC, ri.id ASC;

-- name: DeleteRecipeByVariantID :execrows
DELETE FROM recipes
WHERE product_variant_id = $1;

-- name: CreateProductionBatch :one
INSERT INTO production_batches (
    id,
    product_variant_id,
    quantity_produced,
    total_material_cost_cents,
    notes,
    produced_by
)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetProductionBatchByID :one
SELECT
    pb.*,
    pv.name AS variant_name,
    p.id AS product_id,
    p.name AS product_name,
    u.name AS produced_by_name
FROM production_batches pb
JOIN product_variants pv ON pv.id = pb.product_variant_id
JOIN products p ON p.id = pv.product_id
JOIN users u ON u.id = pb.produced_by
WHERE pb.id = $1;

-- name: CountProductionBatchesByFilter :one
SELECT COUNT(*) FROM production_batches pb
WHERE (sqlc.narg('product_variant_id')::uuid IS NULL OR pb.product_variant_id = sqlc.narg('product_variant_id')::uuid);

-- name: ListProductionBatches :many
SELECT
    pb.*,
    pv.name AS variant_name,
    p.id AS product_id,
    p.name AS product_name,
    u.name AS produced_by_name
FROM production_batches pb
JOIN product_variants pv ON pv.id = pb.product_variant_id
JOIN products p ON p.id = pv.product_id
JOIN users u ON u.id = pb.produced_by
WHERE (sqlc.narg('product_variant_id')::uuid IS NULL OR pb.product_variant_id = sqlc.narg('product_variant_id')::uuid)
ORDER BY pb.created_at DESC, pb.id DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CreateStockMovement :one
INSERT INTO stock_movements (
    id,
    target_type,
    target_id,
    movement_type,
    quantity_delta,
    balance_after,
    unit_cost_cents,
    total_cost_cents,
    reason,
    order_id,
    production_batch_id,
    created_by
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING *;

-- name: CountStockMovementsByTarget :one
SELECT COUNT(*) FROM stock_movements
WHERE target_type = $1 AND target_id = $2;

-- name: CountStockMovementsByTargets :one
SELECT COUNT(*) FROM stock_movements
WHERE target_type = $1 AND target_id = ANY(sqlc.arg('target_ids')::uuid[]);

-- name: CountStockMovementsByFilter :one
SELECT COUNT(*) FROM stock_movements sm
WHERE (sqlc.narg('target_type')::text IS NULL OR sm.target_type = sqlc.narg('target_type')::text)
  AND (sqlc.narg('target_id')::uuid IS NULL OR sm.target_id = sqlc.narg('target_id')::uuid)
  AND (sqlc.narg('movement_type')::text IS NULL OR sm.movement_type = sqlc.narg('movement_type')::text);

-- name: ListStockMovements :many
SELECT
    sm.*,
    COALESCE(u.name, 'Sistema')::text AS created_by_name
FROM stock_movements sm
LEFT JOIN users u ON u.id = sm.created_by
WHERE (sqlc.narg('target_type')::text IS NULL OR sm.target_type = sqlc.narg('target_type')::text)
  AND (sqlc.narg('target_id')::uuid IS NULL OR sm.target_id = sqlc.narg('target_id')::uuid)
  AND (sqlc.narg('movement_type')::text IS NULL OR sm.movement_type = sqlc.narg('movement_type')::text)
ORDER BY sm.created_at DESC, sm.id DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');
