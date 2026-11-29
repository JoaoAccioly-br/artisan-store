-- name: GetSalesReportSummary :one
SELECT
    COALESCE(SUM(total_cents) FILTER (WHERE status <> 'cancelado'), 0)::bigint AS total_revenue_cents,
    COALESCE(SUM(subtotal_cents) FILTER (WHERE status <> 'cancelado'), 0)::bigint AS subtotal_cents,
    COALESCE(SUM(delivery_fee_cents) FILTER (WHERE status <> 'cancelado'), 0)::bigint AS delivery_fee_cents,
    COALESCE(SUM(discount_cents) FILTER (WHERE status <> 'cancelado'), 0)::bigint AS discount_cents,
    COUNT(*) FILTER (WHERE status <> 'cancelado')::bigint AS order_count,
    COUNT(*) FILTER (WHERE status = 'cancelado')::bigint AS cancelled_count,
    COALESCE(SUM(total_cents) FILTER (WHERE status = 'cancelado'), 0)::bigint AS cancelled_total_cents
FROM orders
WHERE created_at >= sqlc.arg('from_at')::timestamptz
  AND created_at <= sqlc.arg('to_at')::timestamptz;

-- name: ListSalesByPaymentMethod :many
SELECT
    payment_method,
    COUNT(*)::bigint AS order_count,
    COALESCE(SUM(total_cents), 0)::bigint AS total_cents
FROM orders
WHERE created_at >= sqlc.arg('from_at')::timestamptz
  AND created_at <= sqlc.arg('to_at')::timestamptz
  AND status <> 'cancelado'
GROUP BY payment_method
ORDER BY total_cents DESC, payment_method ASC;

-- name: ListSalesByOrigin :many
SELECT
    origin,
    COUNT(*)::bigint AS order_count,
    COALESCE(SUM(total_cents), 0)::bigint AS total_cents
FROM orders
WHERE created_at >= sqlc.arg('from_at')::timestamptz
  AND created_at <= sqlc.arg('to_at')::timestamptz
  AND status <> 'cancelado'
GROUP BY origin
ORDER BY total_cents DESC, origin ASC;

-- name: ListSalesTimeSeries :many
SELECT
    to_char(
        date_trunc(sqlc.arg('granularity')::text, created_at AT TIME ZONE 'America/Sao_Paulo'),
        'YYYY-MM-DD'
    )::text AS bucket_date,
    COUNT(*)::bigint AS order_count,
    COALESCE(SUM(total_cents), 0)::bigint AS revenue_cents
FROM orders
WHERE created_at >= sqlc.arg('from_at')::timestamptz
  AND created_at <= sqlc.arg('to_at')::timestamptz
  AND status <> 'cancelado'
GROUP BY 1
ORDER BY 1 ASC;

-- name: ListTopProductsReport :many
SELECT
    oi.product_id,
    oi.product_variant_id,
    MAX(oi.product_name_snapshot)::text AS product_name,
    MAX(oi.variant_name_snapshot)::text AS variant_name,
    COALESCE(SUM(oi.quantity), 0)::bigint AS quantity_sold,
    COUNT(DISTINCT oi.order_id)::bigint AS order_count,
    COALESCE(SUM(oi.price_snapshot_cents * oi.quantity), 0)::bigint AS revenue_cents
FROM order_items oi
INNER JOIN orders o ON o.id = oi.order_id
WHERE o.created_at >= sqlc.arg('from_at')::timestamptz
  AND o.created_at <= sqlc.arg('to_at')::timestamptz
  AND o.status <> 'cancelado'
GROUP BY oi.product_id, oi.product_variant_id
ORDER BY quantity_sold DESC, revenue_cents DESC, oi.product_variant_id ASC
LIMIT sqlc.arg('limit');

-- name: GetMarginsReportTotals :one
SELECT
    COALESCE(SUM(oi.price_snapshot_cents * oi.quantity), 0)::bigint AS revenue_cents,
    COALESCE(SUM(oi.unit_cost_snapshot_cents * oi.quantity), 0)::bigint AS cost_cents,
    COALESCE(SUM((oi.price_snapshot_cents - oi.unit_cost_snapshot_cents) * oi.quantity), 0)::bigint AS gross_profit_cents
FROM order_items oi
INNER JOIN orders o ON o.id = oi.order_id
WHERE o.created_at >= sqlc.arg('from_at')::timestamptz
  AND o.created_at <= sqlc.arg('to_at')::timestamptz
  AND o.status <> 'cancelado';

-- name: ListMarginsReport :many
SELECT
    oi.product_id,
    oi.product_variant_id,
    MAX(oi.product_name_snapshot)::text AS product_name,
    MAX(oi.variant_name_snapshot)::text AS variant_name,
    COALESCE(SUM(oi.quantity), 0)::bigint AS quantity_sold,
    COALESCE(SUM(oi.price_snapshot_cents * oi.quantity), 0)::bigint AS revenue_cents,
    COALESCE(SUM(oi.unit_cost_snapshot_cents * oi.quantity), 0)::bigint AS cost_cents,
    COALESCE(SUM((oi.price_snapshot_cents - oi.unit_cost_snapshot_cents) * oi.quantity), 0)::bigint AS gross_profit_cents
FROM order_items oi
INNER JOIN orders o ON o.id = oi.order_id
WHERE o.created_at >= sqlc.arg('from_at')::timestamptz
  AND o.created_at <= sqlc.arg('to_at')::timestamptz
  AND o.status <> 'cancelado'
GROUP BY oi.product_id, oi.product_variant_id
ORDER BY gross_profit_cents DESC, revenue_cents DESC, oi.product_variant_id ASC
LIMIT sqlc.arg('limit');

-- name: ListActiveMaterialsForStockReport :many
SELECT
    id,
    name,
    base_unit,
    current_stock_milli,
    reserved_stock_milli,
    min_stock_milli,
    avg_cost_micro_cents
FROM materials
WHERE active = TRUE
ORDER BY name ASC, id ASC;

-- name: ListActiveReadyVariantsForStockReport :many
SELECT
    pv.id,
    pv.product_id,
    p.name AS product_name,
    pv.name AS variant_name,
    pv.price_cents,
    pv.current_stock,
    pv.reserved_stock,
    pv.min_stock
FROM product_variants pv
INNER JOIN products p ON p.id = pv.product_id
WHERE pv.active = TRUE
  AND p.active = TRUE
  AND p.service_type = 'pronta_entrega'
ORDER BY p.name ASC, pv.sort_order ASC, pv.name ASC, pv.id ASC;

-- name: GetStockMovementSummary :one
SELECT
    COALESCE(SUM(total_cost_cents) FILTER (WHERE target_type = 'material' AND movement_type = 'entrada_compra'), 0)::bigint AS purchase_spend_cents,
    COALESCE(SUM(total_cost_cents) FILTER (WHERE target_type = 'material' AND movement_type = 'perda'), 0)::bigint AS loss_cost_cents
FROM stock_movements
WHERE created_at >= sqlc.arg('from_at')::timestamptz
  AND created_at <= sqlc.arg('to_at')::timestamptz;

-- name: GetProductionBatchSummary :one
SELECT
    COUNT(*)::bigint AS batch_count,
    COALESCE(SUM(quantity_produced), 0)::bigint AS units_produced,
    COALESCE(SUM(total_material_cost_cents), 0)::bigint AS total_material_cost_cents
FROM production_batches
WHERE created_at >= sqlc.arg('from_at')::timestamptz
  AND created_at <= sqlc.arg('to_at')::timestamptz;
