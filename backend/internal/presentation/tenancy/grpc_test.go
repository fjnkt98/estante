package tenancy

import (
	"context"
	"testing"

	tenancyv1 "github.com/fjnkt98/estante/api/gen/go/tenancy/v1"
	"github.com/fjnkt98/estante/backend/internal/platform/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGetMePermissionDeniedForAPIKey(t *testing.T) {
	s := NewTenancyServer(nil)
	ctx := auth.WithPrincipal(context.Background(), auth.Principal{
		Kind:     auth.KindAPIKey,
		TenantID: uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa"),
		Scopes:   []string{"catalog:read", "catalog:write"},
	})
	_, err := s.GetMe(ctx, &tenancyv1.GetMeRequest{})
	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
}

func TestCreateTenantPermissionDeniedForAPIKey(t *testing.T) {
	s := NewTenancyServer(nil)
	ctx := auth.WithPrincipal(context.Background(), auth.Principal{
		Kind:     auth.KindAPIKey,
		TenantID: uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa"),
		Scopes:   []string{"catalog:read", "catalog:write"},
	})
	_, err := s.CreateTenant(ctx, &tenancyv1.CreateTenantRequest{Name: "Acme"})
	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
}

func TestCreateProjectPermissionDeniedForMember(t *testing.T) {
	s := NewTenancyServer(nil)
	ctx := auth.WithPrincipal(context.Background(), auth.Principal{
		Kind:     auth.KindUser,
		TenantID: uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa"),
		Subject:  "member",
		Role:     "member",
	})
	_, err := s.CreateProject(ctx, &tenancyv1.CreateProjectRequest{Kind: "development", Language: "ja", Currency: "JPY"})
	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
}
