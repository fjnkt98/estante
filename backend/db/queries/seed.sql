-- name: UpsertTenant :exec
INSERT INTO tenants (id, slug, name)
VALUES ($1, $2, $3)
ON CONFLICT (id) DO UPDATE SET slug = EXCLUDED.slug, name = EXCLUDED.name;

-- name: UpsertMember :exec
INSERT INTO tenant_members (tenant_id, user_sub, role)
VALUES ($1, $2, $3)
ON CONFLICT (tenant_id, user_sub) DO UPDATE SET role = EXCLUDED.role;

-- name: UpsertAPIKey :exec
INSERT INTO api_keys (id, tenant_id, name, key_prefix, key_hash, scopes)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (id) DO UPDATE SET key_hash = EXCLUDED.key_hash, scopes = EXCLUDED.scopes, revoked_at = NULL;

-- name: UpsertPublicKey :exec
INSERT INTO public_keys (id, tenant_id, name, key_prefix, key_hash, scopes)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (id) DO UPDATE SET key_hash = EXCLUDED.key_hash, scopes = EXCLUDED.scopes, revoked_at = NULL;

-- name: UpsertGatewayToken :exec
INSERT INTO gateway_tokens (id, tenant_id, name, token_hash)
VALUES ($1, $2, $3, $4)
ON CONFLICT (id) DO UPDATE SET token_hash = EXCLUDED.token_hash, revoked_at = NULL;
