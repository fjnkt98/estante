package search

import (
	"context"
	"testing"

	searchv1 "github.com/fjnkt98/estante/api/gen/go/search/v1"
	"github.com/fjnkt98/estante/backend/internal/platform/auth"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestSearchProductsPermissionDenied(t *testing.T) {
	s := NewSearchServer(nil)
	ctx := auth.WithPrincipal(context.Background(), auth.Principal{
		Kind:     auth.KindUser,
		TenantID: uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa"),
		Role:     "",
		Scopes:   []string{"*"},
	})
	_, err := s.SearchProducts(ctx, &searchv1.SearchProductsRequest{Query: "q"})
	require.Error(t, err)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
}
