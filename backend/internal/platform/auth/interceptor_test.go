package auth

import (
	"context"
	"testing"

	"github.com/fjnkt98/estante/backend/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	acmeTenant   = "0193e8a0-0000-7000-8000-0000000000aa"
	otherTenant  = "0193e8a0-0000-7000-8000-0000000000bb"
	acmeKey      = "est_acme_test_key"
	otherKey     = "est_other_test_key"
	nilTenantKey = "est_nil_tenant_key"
)

func TestGatewayPin(t *testing.T) {
	dir := fakeDirectory{
		apiKeys: map[string]db.ApiKey{
			HashSecret(acmeKey):      apiKey("0193e8a0-0000-7000-8000-0000000000a1", acmeTenant),
			HashSecret(otherKey):     apiKey("0193e8a0-0000-7000-8000-0000000000b1", otherTenant),
			HashSecret(nilTenantKey): {ID: pgUUID(uuid.MustParse("0193e8a0-0000-7000-8000-0000000000a9")), Scopes: []string{"catalog:read"}},
		},
	}
	interceptor := NewInterceptor(dir, nil)

	tests := []struct {
		name       string
		md         metadata.MD
		wantCode   codes.Code
		wantTenant string
	}{
		{
			name: "matching tenant allowed",
			md: metadata.Pairs(
				"authorization", "Bearer "+acmeKey,
				"x-estante-gateway-tenant-id", acmeTenant,
			),
			wantCode:   codes.OK,
			wantTenant: acmeTenant,
		},
		{
			name: "other tenant denied",
			md: metadata.Pairs(
				"authorization", "Bearer "+otherKey,
				"x-estante-gateway-tenant-id", acmeTenant,
			),
			wantCode: codes.PermissionDenied,
		},
		{
			name: "missing pin unpinned",
			md: metadata.Pairs(
				"authorization", "Bearer "+otherKey,
			),
			wantCode:   codes.OK,
			wantTenant: otherTenant,
		},
		{
			name: "invalid pin rejected",
			md: metadata.Pairs(
				"authorization", "Bearer "+acmeKey,
				"x-estante-gateway-tenant-id", "not-a-uuid",
			),
			wantCode: codes.InvalidArgument,
		},
		{
			name: "nil uuid pin rejected",
			md: metadata.Pairs(
				"authorization", "Bearer "+acmeKey,
				"x-estante-gateway-tenant-id", uuid.Nil.String(),
			),
			wantCode: codes.InvalidArgument,
		},
		{
			name: "request tenant header does not override pin",
			md: metadata.Pairs(
				"authorization", "Bearer "+otherKey,
				"x-estante-gateway-tenant-id", acmeTenant,
				"x-estante-tenant-id", acmeTenant,
			),
			wantCode: codes.PermissionDenied,
		},
		{
			name: "pinned request with no credential tenant denied",
			md: metadata.Pairs(
				"authorization", "Bearer "+nilTenantKey,
				"x-estante-gateway-tenant-id", acmeTenant,
			),
			wantCode: codes.PermissionDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := metadata.NewIncomingContext(context.Background(), tt.md)
			got, err := interceptor.Unary()(ctx, nil, &grpc.UnaryServerInfo{FullMethod: "/catalog.v1.CatalogService/GetProduct"}, func(ctx context.Context, _ any) (any, error) {
				p, ok := PrincipalFrom(ctx)
				require.True(t, ok)
				return p, nil
			})
			if tt.wantCode != codes.OK {
				require.Error(t, err)
				assert.Equal(t, tt.wantCode, status.Code(err))
				return
			}
			require.NoError(t, err)
			p, ok := got.(Principal)
			require.True(t, ok)
			assert.Equal(t, tt.wantTenant, p.TenantID.String())
		})
	}
}

type fakeDirectory struct {
	apiKeys map[string]db.ApiKey
}

func (f fakeDirectory) GetAPIKeyByHash(_ context.Context, keyHash string) (db.ApiKey, error) {
	row, ok := f.apiKeys[keyHash]
	if !ok {
		return db.ApiKey{}, pgx.ErrNoRows
	}
	return row, nil
}

func (f fakeDirectory) GetPublicKeyByHash(context.Context, string) (db.PublicKey, error) {
	return db.PublicKey{}, pgx.ErrNoRows
}

func (f fakeDirectory) ListMembershipsBySub(context.Context, string) ([]db.ListMembershipsBySubRow, error) {
	return nil, nil
}

func (f fakeDirectory) GetMembership(context.Context, db.GetMembershipParams) (db.GetMembershipRow, error) {
	return db.GetMembershipRow{}, pgx.ErrNoRows
}

func apiKey(id, tenantID string) db.ApiKey {
	return db.ApiKey{
		ID:       pgUUID(uuid.MustParse(id)),
		TenantID: pgUUID(uuid.MustParse(tenantID)),
		Scopes:   []string{"catalog:read", "catalog:write"},
	}
}
