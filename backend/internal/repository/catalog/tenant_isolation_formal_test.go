//go:build formalverify

package catalog

import (
	"context"
	"testing"

	"github.com/fjnkt98/estante/backend/internal/platform/postgres"
	catalogusecase "github.com/fjnkt98/estante/backend/internal/usecase/catalog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFormalTenantIsolationCatalog(t *testing.T) {
	database := openFormalCatalogDB(t)
	repo := NewProducts(database)
	tenantA := insertRepoTenant(t, database)
	tenantB := insertRepoTenant(t, database)
	productA, eventA := newProductEvent(t, tenantA, "sku-formal-catalog-a")
	productB, eventB := newProductEvent(t, tenantB, "sku-formal-catalog-b")
	require.NoError(t, repo.SaveCreated(context.Background(), productA, eventA))
	require.NoError(t, repo.SaveCreated(context.Background(), productB, eventB))

	got, err := repo.Get(context.Background(), tenantA, productA.ID)
	require.NoError(t, err)
	assert.Equal(t, productA.ID, got.ID)

	_, err = repo.Get(context.Background(), tenantA, productB.ID)
	assert.ErrorIs(t, err, catalogusecase.ErrNotFound)

	listed, err := repo.List(context.Background(), tenantA, 50)
	require.NoError(t, err)
	for _, product := range listed {
		assert.Equal(t, tenantA, product.TenantID)
		assert.NotEqual(t, productB.ID, product.ID)
	}
}

func openFormalCatalogDB(t *testing.T) *postgres.DB {
	t.Helper()
	database, err := postgres.Open(context.Background(), "postgres://estante:estante@localhost:5432/estante?sslmode=disable")
	require.NoError(t, err, "API postgres is required for formal tenant isolation")
	t.Cleanup(database.Close)
	return database
}
