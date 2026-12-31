package postgres

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/fjnkt98/estante/backend/internal/db"
	"github.com/fjnkt98/estante/backend/internal/platform/ids"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithTenantCommitsOnSuccess(t *testing.T) {
	database := openTestDB(t)
	tenantID := insertTenant(t, database)
	productID := ids.V7{}.New()

	err := database.WithTenant(context.Background(), tenantID, func(q *db.Queries) error {
		_, err := q.InsertProduct(context.Background(), db.InsertProductParams{
			ID:         UUID(productID),
			TenantID:   UUID(tenantID),
			Sku:        "sku-commit",
			Name:       "commit",
			PriceCents: 100,
			Currency:   "JPY",
		})
		return err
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

	err := database.WithTenant(context.Background(), tenantID, func(q *db.Queries) error {
		_, err := q.InsertProduct(context.Background(), db.InsertProductParams{
			ID:         UUID(productID),
			TenantID:   UUID(tenantID),
			Sku:        "sku-rollback",
			Name:       "rollback",
			PriceCents: 100,
			Currency:   "JPY",
		})
		require.NoError(t, err)
		return boom
	})
	require.ErrorIs(t, err, boom)

	_, err = adminGetProductSKU(t, productID)
	assert.ErrorIs(t, err, pgx.ErrNoRows)
}

func TestWithTenantHidesOtherTenantRows(t *testing.T) {
	database := openTestDB(t)
	tenantA := insertTenant(t, database)
	tenantB := insertTenant(t, database)
	productA := ids.V7{}.New()
	productB := ids.V7{}.New()

	require.NoError(t, database.WithTenant(context.Background(), tenantA, func(q *db.Queries) error {
		_, err := q.InsertProduct(context.Background(), db.InsertProductParams{
			ID: UUID(productA), TenantID: UUID(tenantA), Sku: "a", Name: "A", PriceCents: 1, Currency: "JPY",
		})
		return err
	}))
	require.NoError(t, database.WithTenant(context.Background(), tenantB, func(q *db.Queries) error {
		_, err := q.InsertProduct(context.Background(), db.InsertProductParams{
			ID: UUID(productB), TenantID: UUID(tenantB), Sku: "b", Name: "B", PriceCents: 1, Currency: "JPY",
		})
		return err
	}))

	var seen []uuid.UUID
	err := database.WithTenant(context.Background(), tenantA, func(q *db.Queries) error {
		rows, err := q.ListProducts(context.Background(), 20)
		if err != nil {
			return err
		}
		for _, row := range rows {
			seen = append(seen, FromUUID(row.ID))
		}
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, []uuid.UUID{productA}, seen)
}

func TestWithTenantSettingDoesNotLeakToPool(t *testing.T) {
	database := openTestDB(t)
	tenantID := insertTenant(t, database)

	require.NoError(t, database.WithTenant(context.Background(), tenantID, func(q *db.Queries) error {
		_, err := q.ListProducts(context.Background(), 1)
		return err
	}))

	var setting string
	err := database.pool.QueryRow(context.Background(), "SELECT current_setting('app.tenant_id', true)").Scan(&setting)
	require.NoError(t, err)
	assert.Empty(t, setting)
}

func TestQueriesWithoutTenantSeesNoProducts(t *testing.T) {
	database := openTestDB(t)
	tenantID := insertTenant(t, database)
	productID := ids.V7{}.New()

	require.NoError(t, database.WithTenant(context.Background(), tenantID, func(q *db.Queries) error {
		_, err := q.InsertProduct(context.Background(), db.InsertProductParams{
			ID: UUID(productID), TenantID: UUID(tenantID), Sku: "hidden", Name: "hidden", PriceCents: 1, Currency: "JPY",
		})
		return err
	}))

	rows, err := database.Queries().ListProducts(context.Background(), 20)
	require.NoError(t, err)
	assert.Empty(t, rows)
}

func openTestDB(t *testing.T) *DB {
	t.Helper()
	database, err := Open(context.Background(), databaseURL())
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
	pool, err := pgxpool.New(context.Background(), adminDatabaseURL())
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	var sku string
	err = pool.QueryRow(context.Background(), "SELECT sku FROM products WHERE id = $1", productID).Scan(&sku)
	return sku, err
}

func databaseURL() string {
	if url := os.Getenv("DATABASE_URL"); url != "" {
		return url
	}
	return "postgres://estante:estante@localhost:5432/estante?sslmode=disable"
}

func adminDatabaseURL() string {
	if url := os.Getenv("ADMIN_DATABASE_URL"); url != "" {
		return url
	}
	return "postgres://postgres:postgres@localhost:5432/estante?sslmode=disable"
}
