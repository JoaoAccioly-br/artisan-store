-- name: CountDeliveryZones :one
SELECT COUNT(*) FROM delivery_zones
WHERE (sqlc.narg('active')::boolean IS NULL OR active = sqlc.narg('active')::boolean);

-- name: ListDeliveryZones :many
SELECT * FROM delivery_zones
WHERE (sqlc.narg('active')::boolean IS NULL OR active = sqlc.narg('active')::boolean)
ORDER BY active DESC, neighborhood ASC, id ASC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: ListActiveDeliveryZones :many
SELECT * FROM delivery_zones
WHERE active = TRUE
ORDER BY neighborhood ASC, id ASC;

-- name: GetDeliveryZoneByID :one
SELECT * FROM delivery_zones
WHERE id = $1;

-- name: CreateDeliveryZone :one
INSERT INTO delivery_zones (
    id,
    neighborhood,
    cep_start,
    cep_end,
    fee_cents,
    estimated_minutes,
    active
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateDeliveryZone :one
UPDATE delivery_zones
SET
    neighborhood = $2,
    cep_start = $3,
    cep_end = $4,
    fee_cents = $5,
    estimated_minutes = $6,
    active = $7,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: CountDeliveriesByZoneID :one
SELECT COUNT(*) FROM deliveries
WHERE delivery_zone_id = $1;

-- name: DeleteDeliveryZone :execrows
DELETE FROM delivery_zones
WHERE id = $1;

-- name: CreateDelivery :one
INSERT INTO deliveries (
    id,
    order_id,
    driver_id,
    delivery_zone_id,
    address_snapshot,
    status,
    fee_cents,
    estimated_minutes,
    failure_reason
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetDeliveryByID :one
SELECT
    d.*,
    o.order_number,
    o.customer_name,
    o.customer_phone,
    o.payment_method,
    o.payment_status,
    o.total_cents,
    o.change_for_cents,
    COALESCE(u.name, '')::text AS driver_name
FROM deliveries d
INNER JOIN orders o ON o.id = d.order_id
LEFT JOIN users u ON u.id = d.driver_id
WHERE d.id = $1;

-- name: GetDeliveryByIDForUpdate :one
SELECT * FROM deliveries
WHERE id = $1
FOR UPDATE;

-- name: GetDeliveryByOrderID :one
SELECT * FROM deliveries
WHERE order_id = $1;

-- name: GetDeliveryByOrderIDForUpdate :one
SELECT * FROM deliveries
WHERE order_id = $1
FOR UPDATE;

-- name: ListDeliveriesByOrderIDs :many
SELECT * FROM deliveries
WHERE order_id = ANY(sqlc.arg('order_ids')::uuid[]);

-- name: CountDeliveries :one
SELECT COUNT(*) FROM deliveries d
WHERE (sqlc.narg('status')::text IS NULL OR d.status = sqlc.narg('status')::text)
  AND (sqlc.narg('driver_id')::uuid IS NULL OR d.driver_id = sqlc.narg('driver_id')::uuid)
  AND (
      sqlc.narg('viewer_driver_id')::uuid IS NULL
      OR d.driver_id = sqlc.narg('viewer_driver_id')::uuid
      OR d.driver_id IS NULL
  );

-- name: ListDeliveries :many
SELECT
    d.*,
    o.order_number,
    o.customer_name,
    o.customer_phone,
    o.payment_method,
    o.payment_status,
    o.total_cents,
    o.change_for_cents,
    COALESCE(u.name, '')::text AS driver_name
FROM deliveries d
INNER JOIN orders o ON o.id = d.order_id
LEFT JOIN users u ON u.id = d.driver_id
WHERE (sqlc.narg('status')::text IS NULL OR d.status = sqlc.narg('status')::text)
  AND (sqlc.narg('driver_id')::uuid IS NULL OR d.driver_id = sqlc.narg('driver_id')::uuid)
  AND (
      sqlc.narg('viewer_driver_id')::uuid IS NULL
      OR d.driver_id = sqlc.narg('viewer_driver_id')::uuid
      OR d.driver_id IS NULL
  )
ORDER BY d.created_at DESC, d.id DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: AssignDeliveryDriver :one
UPDATE deliveries
SET
    driver_id = $2,
    status = $3,
    failure_reason = '',
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateDeliveryStatus :one
UPDATE deliveries
SET
    status = $2,
    failure_reason = $3,
    dispatched_at = $4,
    delivered_at = $5,
    updated_at = NOW()
WHERE id = $1
RETURNING *;
