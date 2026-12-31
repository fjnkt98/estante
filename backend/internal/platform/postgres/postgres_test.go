package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/fjnkt98/estante/backend/internal/db"
	"github.com/fjnkt98/estante/backend/internal/platform/ids"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithTenantReturnsCallbackResult(t *testing.T) {
	database := openTestDB(t)
	tenantID := insertTenant(t, database)

	got, err := WithTenant(context.Background(), database, tenantID, func(q *db.Queries) (string, error) {
		if _, err := q.ListProducts(context.Background(), 1); err != nil {
			return "", err
		}
		return "listed", nil
	})
	require.NoError(t, err)
	assert.Equal(t, "listed", got)
}

func TestWithTenantCommitsOnSuccess(t *testing.T) {
	database := openTestDB(t)
	tenantID := insertTenant(t, database)
	productID := ids.V7{}.New()

	_, err := WithTenant(context.Background(), database, tenantID, func(q *db.Queries) (struct{}, error) {
		_, err := q.InsertProduct(context.Background(), db.InsertProductParams{
			ID:         UUID(productID),
			TenantID:   UUID(tenantID),
			Sku:        "sku-commit",
			Name:       "commit",
			PriceCents: 100,
			Currency:   "JPY",
		})
		return struct{}{}, err
	})
	require.NoError(t, err)

	got, err := adminGetProductSKU(t, productID)
	require.NoError(t, err)
	assert.Equal(t, "sku-commit", got)
}

func TestWithTenantRollsBackOnError(t *testing.T) {
	database := openTestDB(t)
	tenantID := insertTenant(t, database)
	productID := ids.V7{}.New()
	boom := errors.New("boom")

	got, err := WithTenant(context.Background(), database, tenantID, func(q *db.Queries) (string, error) {
		_, err := q.InsertProduct(context.Background(), db.InsertProductParams{
			ID:         UUID(productID),
			TenantID:   UUID(tenantID),
			Sku:        "sku-rollback",
			Name:       "rollback",
			PriceCents: 100,
			Currency:   "JPY",
		})
		require.NoError(t, err)
		return "partial", boom
	})
	require.ErrorIs(t, err, boom)
	assert.Empty(t, got)

	_, err = adminGetProductSKU(t, productID)
	assert.ErrorIs(t, err, pgx.ErrNoRows)
}

func TestWithTenantHidesOtherTenantRows(t *testing.T) {
	database := openTestDB(t)
	tenantA := insertTenant(t, database)
	tenantB := insertTenant(t, database)
	productA := ids.V7{}.New()
	productB := ids.V7{}.New()

	_, err := WithTenant(context.Background(), database, tenantA, func(q *db.Queries) (struct{}, error) {
		_, err := q.InsertProduct(context.Background(), db.InsertProductParams{
			ID: UUID(productA), TenantID: UUID(tenantA), Sku: "a", Name: "A", PriceCents: 1, Currency: "JPY",
		})
		return struct{}{}, err
	})
	require.NoError(t, err)
	_, err = WithTenant(context.Background(), database, tenantB, func(q *db.Queries) (struct{}, error) {
		_, err := q.InsertProduct(context.Background(), db.InsertProductParams{
			ID: UUID(productB), TenantID: UUID(tenantB), Sku: "b", Name: "B", PriceCents: 1, Currency: "JPY",
		})
		return struct{}{}, err
	})
	require.NoError(t, err)

	seen, err := WithTenant(context.Background(), database, tenantA, func(q *db.Queries) ([]uuid.UUID, error) {
		rows, err := q.ListProducts(context.Background(), 20)
		if err != nil {
			return nil, err
		}
		ids := make([]uuid.UUID, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, FromUUID(row.ID))
		}
		return ids, nil
	})
	require.NoError(t, err)
	assert.Equal(t, []uuid.UUID{productA}, seen)
}

func TestWithTenantSettingDoesNotLeakToPool(t *testing.T) {
	database := openTestDB(t)
	tenantID := insertTenant(t, database)

	_, err := WithTenant(context.Background(), database, tenantID, func(q *db.Queries) (struct{}, error) {
		_, err := q.ListProducts(context.Background(), 1)
		return struct{}{}, err
	})
	require.NoError(t, err)

	var setting string
	err = database.pool.QueryRow(context.Background(), "SELECT current_setting('app.tenant_id', true)").Scan(&setting)
	require.NoError(t, err)
	assert.Empty(t, setting)
}

func TestQueriesWithoutTenantSeesNoProducts(t *testing.T) {
	database := openTestDB(t)
	tenantID := insertTenant(t, database)
	productID := ids.V7{}.New()

	_, err := WithTenant(context.Background(), database, tenantID, func(q *db.Queries) (struct{}, error) {
		_, err := q.InsertProduct(context.Background(), db.InsertProductParams{
			ID: UUID(productID), TenantID: UUID(tenantID), Sku: "hidden", Name: "hidden", PriceCents: 1, Currency: "JPY",
		})
		return struct{}{}, err
	})
	require.NoError(t, err)

	rows, err := database.Queries().ListProducts(context.Background(), 20)
	require.NoError(t, err)
	assert.Empty(t, rows)
}

func openTestDB(t *testing.T) *DB {
	t.Helper()
	database, err := Open(context.Background(), "postgres://estante:estante@localhost:5432/estante?sslmode=disable")
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	t.Cleanup(database.Close)
	return database
}

func insertTenant(t *testing.T, database *DB) uuid.UUID {
	t.Helper()
	id := ids.V7{}.New()
	err := database.Queries().UpsertTenant(context.Background(), db.UpsertTenantParams{
		ID:   UUID(id),
		Slug: id.String(),
		Name: "tenant",
	})
	require.NoError(t, err)
	return id
}

func adminGetProductSKU(t *testing.T, productID uuid.UUID) (string, error) {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), "postgres://postgres:postgres@localhost:5432/estante?sslmode=disable")
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	var sku string
	err = pool.QueryRow(context.Background(), "SELECT sku FROM products WHERE id = $1", productID).Scan(&sku)
	return sku, err
}
