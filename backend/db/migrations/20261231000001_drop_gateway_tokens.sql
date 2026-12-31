-- migrate:up
DROP TABLE IF EXISTS gateway_tokens;

-- migrate:down
CREATE TABLE gateway_tokens (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants (id),
    name TEXT NOT NULL,
    token_hash TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    revoked_at TIMESTAMPTZ
);

GRANT SELECT, INSERT, UPDATE, DELETE ON gateway_tokens TO estante;
GRANT SELECT, INSERT, UPDATE, DELETE ON gateway_tokens TO estante_worker;
