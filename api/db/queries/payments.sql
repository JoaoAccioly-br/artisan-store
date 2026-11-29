-- name: CreatePayment :one
INSERT INTO payments (
    id,
    order_id,
    provider,
    method,
    status,
    amount_cents,
    txid,
    external_ref,
    qr_code_payload,
    expires_at,
    paid_at,
    refunded_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING *;

-- name: GetPaymentByTxID :one
SELECT * FROM payments
WHERE txid = $1;

-- name: GetPaymentByTxIDForUpdate :one
SELECT * FROM payments
WHERE txid = $1
FOR UPDATE;

-- name: GetLatestPaymentByOrderID :one
SELECT * FROM payments
WHERE order_id = $1
ORDER BY created_at DESC, id DESC
LIMIT 1;

-- name: ListPaymentsByOrderID :many
SELECT * FROM payments
WHERE order_id = $1
ORDER BY created_at DESC, id DESC;

-- name: ListLatestPaymentsByOrderIDs :many
SELECT DISTINCT ON (order_id) *
FROM payments
WHERE order_id = ANY(sqlc.arg('order_ids')::uuid[])
ORDER BY order_id, created_at DESC, id DESC;

-- name: ListPaidPaymentsByOrderIDForUpdate :many
SELECT * FROM payments
WHERE order_id = $1 AND status = 'pago'
ORDER BY created_at DESC, id DESC
FOR UPDATE;

-- name: MarkPaymentPaid :one
UPDATE payments
SET
    status = 'pago',
    paid_at = $2,
    external_ref = COALESCE(NULLIF(sqlc.arg('external_ref')::text, ''), external_ref),
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: MarkPaymentRefunded :one
UPDATE payments
SET
    status = 'estornado',
    refunded_at = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: ExpirePendingPaymentsByOrderID :exec
UPDATE payments
SET
    status = 'expirado',
    updated_at = NOW()
WHERE order_id = $1 AND status = 'pendente';

-- name: MarkNonPixPendingPaymentsPaidByOrderID :exec
UPDATE payments
SET
    status = 'pago',
    paid_at = $2,
    updated_at = NOW()
WHERE order_id = $1
  AND status = 'pendente'
  AND method <> 'pix_online';
