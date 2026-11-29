-- name: CountCustomers :one
SELECT COUNT(*) FROM customers c
WHERE (sqlc.arg('include_anonymized')::boolean OR c.anonymized_at IS NULL)
  AND (
      sqlc.narg('search')::text IS NULL
      OR c.name ILIKE '%' || sqlc.narg('search')::text || '%'
      OR c.phone ILIKE '%' || sqlc.narg('search')::text || '%'
      OR c.email ILIKE '%' || sqlc.narg('search')::text || '%'
  );

-- name: ListCustomers :many
SELECT c.* FROM customers c
WHERE (sqlc.arg('include_anonymized')::boolean OR c.anonymized_at IS NULL)
  AND (
      sqlc.narg('search')::text IS NULL
      OR c.name ILIKE '%' || sqlc.narg('search')::text || '%'
      OR c.phone ILIKE '%' || sqlc.narg('search')::text || '%'
      OR c.email ILIKE '%' || sqlc.narg('search')::text || '%'
  )
ORDER BY c.name ASC, c.id ASC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: GetCustomerByID :one
SELECT * FROM customers
WHERE id = $1;

-- name: GetCustomerByIDForUpdate :one
SELECT * FROM customers
WHERE id = $1
FOR UPDATE;

-- name: GetActiveCustomerByNormalizedPhone :one
SELECT * FROM customers
WHERE regexp_replace(phone, '[^0-9]+', '', 'g') = $1
  AND regexp_replace(phone, '[^0-9]+', '', 'g') <> ''
  AND anonymized_at IS NULL
LIMIT 1;

-- name: GetActiveCustomerByEmail :one
SELECT * FROM customers
WHERE LOWER(email) = LOWER($1)
  AND email <> ''
  AND anonymized_at IS NULL
LIMIT 1;

-- name: CreateCustomer :one
INSERT INTO customers (
    id,
    name,
    phone,
    email,
    notes
)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: CreateCustomerIfNotExists :one
INSERT INTO customers (
    id,
    name,
    phone,
    email,
    notes
)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT DO NOTHING
RETURNING *;

-- name: UpdateCustomer :one
UPDATE customers
SET
    name = $2,
    phone = $3,
    email = $4,
    notes = $5,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: AnonymizeCustomerByID :one
UPDATE customers
SET
    name = $2,
    phone = '',
    email = '',
    notes = '',
    anonymized_at = COALESCE(anonymized_at, $3),
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: ListCustomerAddresses :many
SELECT * FROM customer_addresses
WHERE customer_id = $1
ORDER BY is_default DESC, created_at DESC, id DESC;

-- name: GetCustomerAddressByID :one
SELECT * FROM customer_addresses
WHERE id = $1 AND customer_id = $2;

-- name: ClearDefaultCustomerAddress :exec
UPDATE customer_addresses
SET
    is_default = FALSE,
    updated_at = NOW()
WHERE customer_id = $1 AND is_default = TRUE;

-- name: CreateCustomerAddress :one
INSERT INTO customer_addresses (
    id,
    customer_id,
    street,
    number,
    complement,
    neighborhood,
    city,
    state,
    zip_code,
    reference,
    is_default
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: UpdateCustomerAddress :one
UPDATE customer_addresses
SET
    street = $3,
    number = $4,
    complement = $5,
    neighborhood = $6,
    city = $7,
    state = $8,
    zip_code = $9,
    reference = $10,
    is_default = $11,
    updated_at = NOW()
WHERE id = $1 AND customer_id = $2
RETURNING *;

-- name: DeleteCustomerAddress :execrows
DELETE FROM customer_addresses
WHERE id = $1 AND customer_id = $2;

-- name: DeleteCustomerAddressesByCustomerID :exec
DELETE FROM customer_addresses
WHERE customer_id = $1;

-- name: CountOrdersByCustomerID :one
SELECT COUNT(*) FROM orders
WHERE customer_id = $1;

-- name: ListOrdersByCustomerID :many
SELECT * FROM orders
WHERE customer_id = $1
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');
