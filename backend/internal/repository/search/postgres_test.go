package search

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/fjnkt98/estante/backend/internal/db"
	catalogdomain "github.com/fjnkt98/estante/backend/internal/domain/catalog"
	"github.com/fjnkt98/estante/backend/internal/platform/ids"
	"github.com/fjnkt98/estante/backend/internal/platform/postgres"
	catalogrepo "github.com/fjnkt98/estante/backend/internal/repository/catalog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchReturnsMatchingTenantProducts(t *testing.T) {
	database := openSearchDB(t)
	tenantID := insertSearchTenant(t, database)
	otherTenant := insertSearchTenant(t, database)
	match := saveSearchProduct(t, database, tenantID, "sku-match", "赤い棚")
	saveSearchProduct(t, database, tenantID, "sku-other", "青い箱")
	saveSearchProduct(t, database, otherTenant, "sku-match-other", "赤い棚")

	got, err := NewProducts(database).Search(context.Background(), tenantID, "赤い", 20)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, match.ID, got[0].ID)
	assert.Equal(t, "赤い棚", got[0].Name)
}

func openSearchDB(t *testing.T) *postgres.DB {
	t.Helper()
	database, err := postgres.Open(context.Background(), searchDatabaseURL())
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	t.Cleanup(database.Close)
	return database
}

func insertSearchTenant(t *testing.T, database *postgres.DB) uuid.UUID {
	t.Helper()
	id := ids.V7{}.New()
	err := database.Queries().UpsertTenant(context.Background(), db.UpsertTenantParams{
		ID: postgres.UUID(id), Slug: id.String(), Name: "tenant",
	})
	require.NoError(t, err)
	return id
}

func saveSearchProduct(t *testing.T, database *postgres.DB, tenantID uuid.UUID, sku, name string) catalogdomain.Product {
	t.Helper()
	product, err := catalogdomain.NewProduct(catalogdomain.NewProductInput{
		ID: ids.V7{}.New(), TenantID: tenantID, SKU: sku, Name: name, PriceCents: 100, Currency: "JPY", Now: time.Now().UTC(),
	})
	require.NoError(t, err)
	event, err := catalogdomain.ProductCreated(ids.V7{}.New(), product, []byte(`{}`))
	require.NoError(t, err)
	require.NoError(t, catalogrepo.NewProducts(database).SaveCreated(context.Background(), product, event))
	return product
}

func searchDatabaseURL() string {
	if url := os.Getenv("DATABASE_URL"); url != "" {
		return url
	}
	return "postgres://estante:estante@localhost:5432/estante?sslmode=disable"
}
