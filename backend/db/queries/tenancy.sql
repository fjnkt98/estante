-- name: InsertTenant :exec
INSERT INTO tenants (id, slug, name)
VALUES ($1, $2, $3);

-- name: InsertMember :exec
INSERT INTO tenant_members (tenant_id, user_sub, role)
VALUES ($1, $2, $3);

-- name: TenantSlugExists :one
SELECT EXISTS(SELECT 1 FROM tenants WHERE slug = $1);

-- name: InsertProject :exec
INSERT INTO projects (id, tenant_id, kind, language, currency)
VALUES ($1, $2, $3, $4, $5);

-- name: ListProjectsBySub :many
SELECT p.id, p.tenant_id, p.kind, p.language, p.currency
FROM projects p
JOIN tenant_members m ON m.tenant_id = p.tenant_id
WHERE m.user_sub = $1
ORDER BY p.created_at;
