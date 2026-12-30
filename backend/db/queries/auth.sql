-- name: GetAPIKeyByHash :one
SELECT id, tenant_id, name, key_prefix, key_hash, scopes, created_at, revoked_at
FROM api_keys
WHERE key_hash = $1;

-- name: GetPublicKeyByHash :one
SELECT id, tenant_id, name, key_prefix, key_hash, scopes, created_at, revoked_at
FROM public_keys
WHERE key_hash = $1;

-- name: GetGatewayTokenByHash :one
SELECT id, tenant_id, name, token_hash, created_at, revoked_at
FROM gateway_tokens
WHERE token_hash = $1;

-- name: ListMembershipsBySub :many
SELECT m.tenant_id, t.slug, t.name, m.role
FROM tenant_members m
JOIN tenants t ON t.id = m.tenant_id
WHERE m.user_sub = $1
ORDER BY t.slug;

-- name: GetMembership :one
SELECT tenant_id, user_sub, role
FROM tenant_members
WHERE tenant_id = $1 AND user_sub = $2;
