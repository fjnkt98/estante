//go:build formalverify

package search

import (
	"context"
	"testing"

	"github.com/fjnkt98/estante/backend/internal/platform/postgres"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFormalTenantIsolationSearch(t *testing.T) {
	database := openFormalSearchDB(t)
	tenantA := insertSearchTenant(t, database)
	tenantB := insertSearchTenant(t, database)
	productA := saveSearchProduct(t, database, tenantA, "sku-formal-search-a", "shared shelf")
	saveSearchProduct(t, database, tenantB, "sku-formal-search-b", "shared shelf")

	got, err := NewProducts(database).Search(context.Background(), tenantA, "shared", 20)
	require.NoError(t, err)
	require.NotEmpty(t, got)
	for _, product := range got {
		assert.Equal(t, tenantA, product.TenantID)
		assert.NotEqual(t, "sku-formal-search-b", product.SKU)
	}
	assert.Equal(t, productA.ID, got[0].ID)
}

func openFormalSearchDB(t *testing.T) *postgres.DB {
	t.Helper()
	database, err := postgres.Open(context.Background(), "postgres://estante:estante@localhost:5432/estante?sslmode=disable")
	require.NoError(t, err, "API postgres is required for formal tenant isolation")
	t.Cleanup(database.Close)
	return database
}
