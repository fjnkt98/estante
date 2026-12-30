-- name: InsertProduct :one
INSERT INTO products (id, tenant_id, sku, name, description, price_cents, currency)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, tenant_id, sku, name, description, price_cents, currency, created_at, updated_at;

-- name: GetProduct :one
SELECT id, tenant_id, sku, name, description, price_cents, currency, created_at, updated_at
FROM products
WHERE id = $1;

-- name: ListProducts :many
SELECT id, tenant_id, sku, name, description, price_cents, currency, created_at, updated_at
FROM products
ORDER BY created_at DESC
LIMIT $1;

-- name: SearchProducts :many
SELECT id, tenant_id, sku, name, description, price_cents, currency, created_at, updated_at
FROM products
WHERE $1 = '' OR name ILIKE '%' || $1 || '%' OR sku ILIKE '%' || $1 || '%'
ORDER BY created_at DESC
LIMIT $2;

-- name: InsertOutbox :exec
INSERT INTO outbox (id, tenant_id, aggregate_type, aggregate_id, event_type, payload)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: ListUnpublishedOutbox :many
SELECT id, tenant_id, aggregate_type, aggregate_id, event_type, payload, created_at, published_at
FROM outbox
WHERE published_at IS NULL
ORDER BY created_at
LIMIT $1;

-- name: MarkOutboxPublished :exec
UPDATE outbox
SET published_at = now()
WHERE id = $1 AND published_at IS NULL;
