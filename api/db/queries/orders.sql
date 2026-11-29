-- name: ListProductIDsByVariantIDs :many
SELECT DISTINCT product_id
FROM product_variants
WHERE id = ANY(sqlc.arg('variant_ids')::uuid[])
ORDER BY product_id ASC;

-- name: ListProductsByIDsForKeyShare :many
SELECT * FROM products
WHERE id = ANY(sqlc.arg('ids')::uuid[])
ORDER BY id ASC
FOR KEY SHARE;

-- name: ListProductVariantsByIDsForUpdate :many
SELECT * FROM product_variants
WHERE id = ANY(sqlc.arg('ids')::uuid[])
ORDER BY id ASC
FOR NO KEY UPDATE;

-- name: ListRecipesByVariantIDsForKeyShare :many
SELECT * FROM recipes
WHERE product_variant_id = ANY(sqlc.arg('variant_ids')::uuid[])
ORDER BY id ASC
FOR KEY SHARE;

-- name: UpdateProductVariantStockBalances :one
UPDATE product_variants
SET
    current_stock = $2,
    reserved_stock = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateMaterialStockBalances :one
UPDATE materials
SET
    current_stock_milli = $2,
    reserved_stock_milli = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: GetOrderIdempotencyKey :one
SELECT * FROM order_idempotency_keys
WHERE idempotency_key = $1;

-- name: CreateOrderIdempotencyKey :one
INSERT INTO order_idempotency_keys (
    idempotency_key,
    request_hash,
    order_id,
    expires_at
)
VALUES ($1, $2, $3, $4)
ON CONFLICT (idempotency_key) DO NOTHING
RETURNING *;

-- name: DeleteExpiredOrderIdempotencyKey :execrows
DELETE FROM order_idempotency_keys
WHERE idempotency_key = $1 AND expires_at <= $2;

-- name: CreateOrder :one
INSERT INTO orders (
    id,
    public_token,
    customer_id,
    customer_name,
    customer_phone,
    customer_email,
    delivery_address,
    origin,
    order_type,
    status,
    subtotal_cents,
    delivery_fee_cents,
    discount_cents,
    total_cents,
    payment_method,
    change_for_cents,
    payment_status,
    notes,
    cancellation_reason,
    scheduled_for,
    reservation_expires_at,
    created_by
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22
)
RETURNING *;

-- name: CreateOrderItem :one
INSERT INTO order_items (
    id,
    order_id,
    product_id,
    product_variant_id,
    product_name_snapshot,
    variant_name_snapshot,
    service_type_snapshot,
    price_snapshot_cents,
    unit_cost_snapshot_cents,
    quantity,
    notes
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: CreateOrderStockReservation :one
INSERT INTO order_stock_reservations (
    id,
    order_id,
    target_type,
    target_id,
    quantity,
    status
)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetOrderByID :one
SELECT * FROM orders
WHERE id = $1;

-- name: GetOrderByIDForUpdate :one
SELECT * FROM orders
WHERE id = $1
FOR UPDATE;

-- name: ListOrderItemsByOrderID :many
SELECT * FROM order_items
WHERE order_id = $1
ORDER BY created_at ASC, id ASC;

-- name: ListOrderItemsByOrderIDs :many
SELECT * FROM order_items
WHERE order_id = ANY(sqlc.arg('order_ids')::uuid[])
ORDER BY order_id ASC, created_at ASC, id ASC;

-- name: ListOrderStockReservationsByOrderIDForUpdate :many
SELECT * FROM order_stock_reservations
WHERE order_id = $1
ORDER BY target_type ASC, target_id ASC
FOR UPDATE;

-- name: UpdateOrderStockReservationStatus :one
UPDATE order_stock_reservations
SET
    status = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateOrderState :one
UPDATE orders
SET
    status = $2,
    payment_status = $3,
    reservation_expires_at = $4,
    confirmed_at = $5,
    cancelled_at = $6,
    cancellation_reason = $7,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: CountOrdersByFilter :one
SELECT COUNT(*) FROM orders o
WHERE (sqlc.narg('status')::text IS NULL OR o.status = sqlc.narg('status')::text)
  AND (sqlc.narg('origin')::text IS NULL OR o.origin = sqlc.narg('origin')::text)
  AND (sqlc.narg('payment_method')::text IS NULL OR o.payment_method = sqlc.narg('payment_method')::text)
  AND (sqlc.narg('payment_status')::text IS NULL OR o.payment_status = sqlc.narg('payment_status')::text)
  AND (sqlc.narg('from_at')::timestamptz IS NULL OR o.created_at >= sqlc.narg('from_at')::timestamptz)
  AND (sqlc.narg('to_at')::timestamptz IS NULL OR o.created_at <= sqlc.narg('to_at')::timestamptz);

-- name: ListOrders :many
SELECT o.* FROM orders o
WHERE (sqlc.narg('status')::text IS NULL OR o.status = sqlc.narg('status')::text)
  AND (sqlc.narg('origin')::text IS NULL OR o.origin = sqlc.narg('origin')::text)
  AND (sqlc.narg('payment_method')::text IS NULL OR o.payment_method = sqlc.narg('payment_method')::text)
  AND (sqlc.narg('payment_status')::text IS NULL OR o.payment_status = sqlc.narg('payment_status')::text)
  AND (sqlc.narg('from_at')::timestamptz IS NULL OR o.created_at >= sqlc.narg('from_at')::timestamptz)
  AND (sqlc.narg('to_at')::timestamptz IS NULL OR o.created_at <= sqlc.narg('to_at')::timestamptz)
ORDER BY o.created_at DESC, o.id DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: ListExpiredPixOrdersForUpdateSkipLocked :many
SELECT * FROM orders
WHERE status = 'novo'
  AND payment_method = 'pix_online'
  AND payment_status = 'pendente'
  AND reservation_expires_at IS NOT NULL
  AND reservation_expires_at <= sqlc.arg('now_at')::timestamptz
ORDER BY reservation_expires_at ASC, id ASC
LIMIT sqlc.arg('limit')
FOR UPDATE SKIP LOCKED;

-- name: ScrubOrderCustomerPIIByCustomerID :exec
UPDATE orders
SET
    customer_name = $2,
    customer_phone = '',
    customer_email = '',
    delivery_address = CASE
        WHEN delivery_address IS NULL THEN NULL
        ELSE jsonb_build_object(
            'street', 'Anonimizado',
            'number', 'S/N',
            'complement', '',
            'neighborhood', COALESCE(delivery_address->>'neighborhood', ''),
            'city', COALESCE(delivery_address->>'city', ''),
            'state', COALESCE(delivery_address->>'state', ''),
            'zip_code', COALESCE(delivery_address->>'zip_code', ''),
            'reference', ''
        )
    END,
    updated_at = NOW()
WHERE customer_id = $1;

-- name: ScrubDeliveryAddressSnapshotByCustomerID :exec
UPDATE deliveries d
SET
    address_snapshot = jsonb_build_object(
        'street', 'Anonimizado',
        'number', 'S/N',
        'complement', '',
        'neighborhood', COALESCE(d.address_snapshot->>'neighborhood', ''),
        'city', COALESCE(d.address_snapshot->>'city', ''),
        'state', COALESCE(d.address_snapshot->>'state', ''),
        'zip_code', COALESCE(d.address_snapshot->>'zip_code', ''),
        'reference', ''
    ),
    updated_at = NOW()
FROM orders o
WHERE d.order_id = o.id
  AND o.customer_id = $1;
