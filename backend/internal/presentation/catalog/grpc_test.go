package catalog

import (
	"context"
	"testing"

	catalogv1 "github.com/fjnkt98/estante/api/gen/go/catalog/v1"
	"github.com/fjnkt98/estante/backend/internal/platform/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestCreateProductPermissionDenied(t *testing.T) {
	s := NewCatalogServer(nil)
	tenantID := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa")

	tests := []struct {
		name      string
		principal auth.Principal
	}{
		{name: "public key", principal: auth.Principal{Kind: auth.KindPublicKey, TenantID: tenantID, Scopes: []string{"catalog:write"}}},
		{name: "secret key without write scope", principal: auth.Principal{Kind: auth.KindAPIKey, TenantID: tenantID, Scopes: []string{"catalog:read"}}},
		{name: "console user with empty role", principal: auth.Principal{Kind: auth.KindUser, TenantID: tenantID, Role: "", Scopes: []string{"*"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := auth.WithPrincipal(context.Background(), tt.principal)
			_, err := s.CreateProduct(ctx, &catalogv1.CreateProductRequest{Sku: "sku", Name: "n", PriceCents: 1, Currency: "JPY"})
			require.Error(t, err)
			assert.Equal(t, codes.PermissionDenied, status.Code(err))
		})
	}
}

func TestGetProductPermissionDenied(t *testing.T) {
	s := NewCatalogServer(nil)
	ctx := auth.WithPrincipal(context.Background(), auth.Principal{
		Kind:     auth.KindUser,
		TenantID: uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa"),
		Role:     "",
		Scopes:   []string{"*"},
	})
	_, err := s.GetProduct(ctx, &catalogv1.GetProductRequest{Id: uuid.MustParse("0193e8a0-0000-7000-8000-000000000001").String()})
	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
}
