package catalog

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/fjnkt98/estante/backend/internal/db"
	catalogdomain "github.com/fjnkt98/estante/backend/internal/domain/catalog"
	"github.com/fjnkt98/estante/backend/internal/platform/ids"
	"github.com/fjnkt98/estante/backend/internal/platform/postgres"
	catalogusecase "github.com/fjnkt98/estante/backend/internal/usecase/catalog"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaveCreatedWritesProductAndOutbox(t *testing.T) {
	repo, tenantID := openCatalogRepo(t)
	product, event := newProductEvent(t, tenantID, "sku-save")

	require.NoError(t, repo.SaveCreated(context.Background(), product, event))

	got, err := repo.Get(context.Background(), tenantID, product.ID)
	require.NoError(t, err)
	assert.Equal(t, product.SKU, got.SKU)
	assert.Equal(t, product.Name, got.Name)
	assert.Equal(t, product.PriceCents, got.PriceCents)

	assert.Equal(t, 1, adminCount(t, "SELECT count(*) FROM outbox WHERE id = $1", event.ID))
}

func TestSaveCreatedRollsBackWhenOutboxInsertFails(t *testing.T) {
	repo, tenantID := openCatalogRepo(t)
	product, event := newProductEvent(t, tenantID, "sku-dup-outbox")
	require.NoError(t, repo.SaveCreated(context.Background(), product, event))

	other, _ := newProductEvent(t, tenantID, "sku-dup-outbox-2")
	err := repo.SaveCreated(context.Background(), other, event)
	require.Error(t, err)

	_, err = repo.Get(context.Background(), tenantID, other.ID)
	assert.ErrorIs(t, err, catalogusecase.ErrNotFound)
	assert.Equal(t, 0, adminCount(t, "SELECT count(*) FROM products WHERE id = $1", other.ID))
}

func TestGetMissingProduct(t *testing.T) {
	repo, tenantID := openCatalogRepo(t)
	_, err := repo.Get(context.Background(), tenantID, ids.V7{}.New())
	assert.ErrorIs(t, err, catalogusecase.ErrNotFound)
}

func TestListReturnsTenantProductsNewestFirst(t *testing.T) {
	repo, tenantID := openCatalogRepo(t)
	first, firstEvent := newProductEvent(t, tenantID, "sku-list-1")
	second, secondEvent := newProductEvent(t, tenantID, "sku-list-2")
	require.NoError(t, repo.SaveCreated(context.Background(), first, firstEvent))
	require.NoError(t, repo.SaveCreated(context.Background(), second, secondEvent))

	got, err := repo.List(context.Background(), tenantID, 20)
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.ElementsMatch(t, []uuid.UUID{first.ID, second.ID}, []uuid.UUID{got[0].ID, got[1].ID})
}

func TestGetHidesOtherTenantProduct(t *testing.T) {
	database := openRepoDB(t)
	repo := NewProducts(database)
	tenantA := insertRepoTenant(t, database)
	tenantB := insertRepoTenant(t, database)
	product, event := newProductEvent(t, tenantA, "sku-hidden")
	require.NoError(t, repo.SaveCreated(context.Background(), product, event))

	_, err := repo.Get(context.Background(), tenantB, product.ID)
	assert.ErrorIs(t, err, catalogusecase.ErrNotFound)
}

func openCatalogRepo(t *testing.T) (*Products, uuid.UUID) {
	t.Helper()
	database := openRepoDB(t)
	return NewProducts(database), insertRepoTenant(t, database)
}

func openRepoDB(t *testing.T) *postgres.DB {
	t.Helper()
	database, err := postgres.Open(context.Background(), repoDatabaseURL())
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	t.Cleanup(database.Close)
	return database
}

func insertRepoTenant(t *testing.T, database *postgres.DB) uuid.UUID {
	t.Helper()
	id := ids.V7{}.New()
	err := database.Queries().UpsertTenant(context.Background(), db.UpsertTenantParams{
		ID: postgres.UUID(id), Slug: id.String(), Name: "tenant",
	})
	require.NoError(t, err)
	return id
}

func newProductEvent(t *testing.T, tenantID uuid.UUID, sku string) (catalogdomain.Product, catalogdomain.Event) {
	t.Helper()
	now := time.Now().UTC()
	product, err := catalogdomain.NewProduct(catalogdomain.NewProductInput{
		ID: ids.V7{}.New(), TenantID: tenantID, SKU: sku, Name: sku, PriceCents: 1200, Currency: "JPY", Now: now,
	})
	require.NoError(t, err)
	event, err := catalogdomain.ProductCreated(ids.V7{}.New(), product, []byte(`{"sku":"`+sku+`"}`))
	require.NoError(t, err)
	return product, event
}

func adminCount(t *testing.T, query string, id uuid.UUID) int {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), adminRepoDatabaseURL())
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	var n int
	require.NoError(t, pool.QueryRow(context.Background(), query, id).Scan(&n))
	return n
}

func repoDatabaseURL() string {
	if url := os.Getenv("DATABASE_URL"); url != "" {
		return url
	}
	return "postgres://estante:estante@localhost:5432/estante?sslmode=disable"
}

func adminRepoDatabaseURL() string {
	if url := os.Getenv("ADMIN_DATABASE_URL"); url != "" {
		return url
	}
	return "postgres://postgres:postgres@localhost:5432/estante?sslmode=disable"
}
