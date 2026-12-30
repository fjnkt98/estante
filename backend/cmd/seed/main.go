package main

import (
	"context"
	"fmt"
	"os"

	"github.com/fjnkt98/estante/backend/internal/db"
	"github.com/fjnkt98/estante/backend/internal/platform/auth"
	"github.com/fjnkt98/estante/backend/internal/platform/postgres"
	"github.com/google/uuid"
)

const (
	acmeTenant  = "0193e8a0-0000-7000-8000-0000000000aa"
	otherTenant = "0193e8a0-0000-7000-8000-0000000000bb"
	acmeAPIKey  = "est_acme_local_secret_key"
	otherAPIKey = "est_other_local_secret_key"
	acmePublic  = "pub_acme_local_widget_key"
	acmeGateway = "gw_acme_local_gateway_token"
)

func main() {
	ctx := context.Background()
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://postgres:postgres@localhost:5432/estante?sslmode=disable"
	}
	dbx, err := postgres.Open(ctx, databaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "database: %v\n", err)
		os.Exit(1)
	}
	defer dbx.Close()
	q := dbx.Queries()

	must(q.UpsertTenant(ctx, db.UpsertTenantParams{ID: postgres.UUID(uuid.MustParse(acmeTenant)), Slug: "acme", Name: "Acme"}))
	must(q.UpsertTenant(ctx, db.UpsertTenantParams{ID: postgres.UUID(uuid.MustParse(otherTenant)), Slug: "other", Name: "Other"}))

	sub := os.Getenv("CONSOLE_USER_SUB")
	if sub == "" {
		sub = "local-console-user"
	}
	must(q.UpsertMember(ctx, db.UpsertMemberParams{TenantID: postgres.UUID(uuid.MustParse(acmeTenant)), UserSub: sub, Role: "owner"}))

	must(q.UpsertAPIKey(ctx, db.UpsertAPIKeyParams{
		ID: postgres.UUID(uuid.MustParse("0193e8a0-0000-7000-8000-0000000000a1")), TenantID: postgres.UUID(uuid.MustParse(acmeTenant)),
		Name: "acme-server", KeyPrefix: "est_acme", KeyHash: auth.HashSecret(acmeAPIKey), Scopes: []string{"catalog:read", "catalog:write"},
	}))
	must(q.UpsertAPIKey(ctx, db.UpsertAPIKeyParams{
		ID: postgres.UUID(uuid.MustParse("0193e8a0-0000-7000-8000-0000000000b1")), TenantID: postgres.UUID(uuid.MustParse(otherTenant)),
		Name: "other-server", KeyPrefix: "est_other", KeyHash: auth.HashSecret(otherAPIKey), Scopes: []string{"catalog:read", "catalog:write"},
	}))
	must(q.UpsertPublicKey(ctx, db.UpsertPublicKeyParams{
		ID: postgres.UUID(uuid.MustParse("0193e8a0-0000-7000-8000-0000000000a2")), TenantID: postgres.UUID(uuid.MustParse(acmeTenant)),
		Name: "acme-widget", KeyPrefix: "pub_acme", KeyHash: auth.HashSecret(acmePublic), Scopes: []string{"catalog:read"},
	}))
	must(q.UpsertGatewayToken(ctx, db.UpsertGatewayTokenParams{
		ID: postgres.UUID(uuid.MustParse("0193e8a0-0000-7000-8000-0000000000a3")), TenantID: postgres.UUID(uuid.MustParse(acmeTenant)),
		Name: "acme-gateway", TokenHash: auth.HashSecret(acmeGateway),
	}))

	fmt.Printf("ACME_TENANT_ID=%s\n", acmeTenant)
	fmt.Printf("OTHER_TENANT_ID=%s\n", otherTenant)
	fmt.Printf("ACME_API_KEY=%s\n", acmeAPIKey)
	fmt.Printf("OTHER_API_KEY=%s\n", otherAPIKey)
	fmt.Printf("ACME_PUBLIC_KEY=%s\n", acmePublic)
	fmt.Printf("ACME_GATEWAY_TOKEN=%s\n", acmeGateway)
	fmt.Printf("CONSOLE_USER_SUB=%s\n", sub)
}

func must(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "seed: %v\n", err)
		os.Exit(1)
	}
}
