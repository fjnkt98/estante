//go:build formalverify

package postgres

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/fjnkt98/estante/backend/internal/db"
	"github.com/fjnkt98/estante/backend/internal/platform/ids"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	formalAPIURL   = "postgres://estante:estante@localhost:5432/estante?sslmode=disable"
	formalAdminURL = "postgres://postgres:postgres@localhost:5432/estante?sslmode=disable"
)

// TestFormalTenantIsolation checks that the API role never sees or writes
// another tenant's products or outbox rows. It fails when Postgres is down:
// a skip would look like a pass.
func TestFormalTenantIsolation(t *testing.T) {
	ctx := context.Background()
	admin := openFormalPool(t, formalAdminURL, 2)
	api := openFormalAPI(t)

	tenantA := insertFormalTenant(t, admin, "formal-a")
	tenantB := insertFormalTenant(t, admin, "formal-b")
	productA := insertFormalProduct(t, api, tenantA, "sku-formal-a", "alpha shelf")
	productB := insertFormalProduct(t, api, tenantB, "sku-formal-b", "beta shelf")
	outboxA := insertFormalOutbox(t, admin, tenantA, productA)
	outboxB := insertFormalOutbox(t, admin, tenantB, productB)

	t.Run("get hides the other tenant", func(t *testing.T) {
		_, err := api.WithTenant(ctx, tenantA, func(q *db.Queries) (db.Product, error) {
			return q.GetProduct(ctx, UUID(productB))
		})
		require.Error(t, err)

		got, err := api.WithTenant(ctx, tenantA, func(q *db.Queries) (db.Product, error) {
			return q.GetProduct(ctx, UUID(productA))
		})
		require.NoError(t, err)
		assert.Equal(t, productA, FromUUID(got.ID))
		assert.Equal(t, tenantA, FromUUID(got.TenantID))
	})

	t.Run("list returns only the active tenant", func(t *testing.T) {
		assertOnlyTenantProducts(t, api, tenantA, productA)
		assertOnlyTenantProducts(t, api, tenantB, productB)
	})

	t.Run("search returns only the active tenant", func(t *testing.T) {
		rows, err := api.WithTenant(ctx, tenantA, func(q *db.Queries) ([]db.Product, error) {
			return q.SearchProducts(ctx, db.SearchProductsParams{Column1: "shelf", Limit: 20})
		})
		require.NoError(t, err)
		require.Len(t, rows, 1)
		assert.Equal(t, productA, FromUUID(rows[0].ID))
		assert.Equal(t, tenantA, FromUUID(rows[0].TenantID))
	})

	t.Run("queries without WithTenant see no products or outbox", func(t *testing.T) {
		products, err := api.Queries().ListProducts(ctx, 20)
		require.NoError(t, err)
		assert.Empty(t, products)

		outbox, err := api.Queries().ListUnpublishedOutbox(ctx, 20)
		require.NoError(t, err)
		assert.Empty(t, outbox)
	})

	t.Run("WithTenant does not leak app.tenant_id onto the pool", func(t *testing.T) {
		_, err := api.WithTenant(ctx, tenantA, func(q *db.Queries) (struct{}, error) {
			_, err := q.ListProducts(ctx, 1)
			return struct{}{}, err
		})
		require.NoError(t, err)

		var setting string
		err = api.pool.QueryRow(ctx, "SELECT current_setting('app.tenant_id', true)").Scan(&setting)
		require.NoError(t, err)
		assert.Empty(t, setting)

		products, err := api.Queries().ListProducts(ctx, 20)
		require.NoError(t, err)
		assert.Empty(t, products)
	})

	t.Run("insert with another tenant id is rejected", func(t *testing.T) {
		foreignID := ids.V7{}.New()
		_, err := api.WithTenant(ctx, tenantA, func(q *db.Queries) (struct{}, error) {
			_, err := q.InsertProduct(ctx, db.InsertProductParams{
				ID: UUID(foreignID), TenantID: UUID(tenantB), Sku: "sku-cross", Name: "cross", PriceCents: 1, Currency: "JPY",
			})
			return struct{}{}, err
		})
		require.Error(t, err)
		assert.Equal(t, 0, adminCount(t, admin, "SELECT count(*) FROM products WHERE id = $1", foreignID))
	})

	t.Run("outbox rows stay inside WithTenant", func(t *testing.T) {
		rows, err := api.WithTenant(ctx, tenantA, func(q *db.Queries) ([]db.Outbox, error) {
			return q.ListUnpublishedOutbox(ctx, 20)
		})
		require.NoError(t, err)
		ids := make([]uuid.UUID, 0, len(rows))
		for _, row := range rows {
			assert.Equal(t, tenantA, FromUUID(row.TenantID))
			ids = append(ids, FromUUID(row.ID))
		}
		assert.Contains(t, ids, outboxA)
		assert.NotContains(t, ids, outboxB)
	})

	t.Run("concurrent WithTenant reads stay isolated", func(t *testing.T) {
		var wg sync.WaitGroup
		errCh := make(chan error, 40)
		for i := 0; i < 20; i++ {
			wg.Add(2)
			go func() {
				defer wg.Done()
				if err := checkTenantProducts(api, tenantA, productA); err != nil {
					errCh <- err
				}
			}()
			go func() {
				defer wg.Done()
				if err := checkTenantProducts(api, tenantB, productB); err != nil {
					errCh <- err
				}
			}()
		}
		wg.Wait()
		close(errCh)
		for err := range errCh {
			require.NoError(t, err)
		}
	})
}

func openFormalAPI(t *testing.T) *DB {
	t.Helper()
	cfg, err := pgxpool.ParseConfig(formalAPIURL)
	require.NoError(t, err)
	cfg.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	require.NoError(t, err, "API postgres is required for formal tenant isolation")
	require.NoError(t, pool.Ping(context.Background()))
	database := &DB{pool: pool, q: db.New(pool)}
	t.Cleanup(database.Close)
	return database
}

func openFormalPool(t *testing.T, url string, maxConns int32) *pgxpool.Pool {
	t.Helper()
	cfg, err := pgxpool.ParseConfig(url)
	require.NoError(t, err)
	cfg.MaxConns = maxConns
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	require.NoError(t, err, "admin postgres is required for formal tenant isolation")
	require.NoError(t, pool.Ping(context.Background()))
	t.Cleanup(pool.Close)
	return pool
}

func insertFormalTenant(t *testing.T, admin *pgxpool.Pool, slug string) uuid.UUID {
	t.Helper()
	id := ids.V7{}.New()
	_, err := admin.Exec(context.Background(),
		"INSERT INTO tenants (id, slug, name) VALUES ($1, $2, $3)",
		id, slug+"-"+id.String(), slug)
	require.NoError(t, err)
	return id
}

func insertFormalProduct(t *testing.T, api *DB, tenantID uuid.UUID, sku, name string) uuid.UUID {
	t.Helper()
	id := ids.V7{}.New()
	_, err := api.WithTenant(context.Background(), tenantID, func(q *db.Queries) (struct{}, error) {
		_, err := q.InsertProduct(context.Background(), db.InsertProductParams{
			ID: UUID(id), TenantID: UUID(tenantID), Sku: sku, Name: name, PriceCents: 100, Currency: "JPY",
		})
		return struct{}{}, err
	})
	require.NoError(t, err)
	return id
}

func insertFormalOutbox(t *testing.T, admin *pgxpool.Pool, tenantID, productID uuid.UUID) uuid.UUID {
	t.Helper()
	id := ids.V7{}.New()
	_, err := admin.Exec(context.Background(),
		`INSERT INTO outbox (id, tenant_id, aggregate_type, aggregate_id, event_type, payload)
		 VALUES ($1, $2, 'product', $3, 'product.created', '{}'::jsonb)`,
		id, tenantID, productID)
	require.NoError(t, err)
	return id
}

func assertOnlyTenantProducts(t *testing.T, api *DB, tenantID, productID uuid.UUID) {
	t.Helper()
	require.NoError(t, checkTenantProducts(api, tenantID, productID))
}

func checkTenantProducts(api *DB, tenantID, productID uuid.UUID) error {
	rows, err := api.WithTenant(context.Background(), tenantID, func(q *db.Queries) ([]db.Product, error) {
		return q.ListProducts(context.Background(), 50)
	})
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("tenant %s saw no products", tenantID)
	}
	found := false
	for _, row := range rows {
		if FromUUID(row.TenantID) != tenantID {
			return fmt.Errorf("tenant %s saw product %s owned by %s", tenantID, FromUUID(row.ID), FromUUID(row.TenantID))
		}
		if FromUUID(row.ID) == productID {
			found = true
		}
	}
	if !found {
		return fmt.Errorf("tenant %s did not see its product %s", tenantID, productID)
	}
	return nil
}

func adminCount(t *testing.T, admin *pgxpool.Pool, query string, id uuid.UUID) int {
	t.Helper()
	var n int
	require.NoError(t, admin.QueryRow(context.Background(), query, id).Scan(&n))
	return n
}
