package catalog

import (
	"context"
	"errors"

	"github.com/fjnkt98/estante/backend/internal/db"
	catalogdomain "github.com/fjnkt98/estante/backend/internal/domain/catalog"
	"github.com/fjnkt98/estante/backend/internal/platform/postgres"
	catalogusecase "github.com/fjnkt98/estante/backend/internal/usecase/catalog"
	"github.com/fjnkt98/estante/observability"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"
	"strings"
)

type Products struct {
	db *postgres.DB
}

func NewProducts(db *postgres.DB) *Products {
	return &Products{db: db}
}

func (r *Products) SaveCreated(ctx context.Context, product catalogdomain.Product, event catalogdomain.Event) error {
	ctx, span := observability.Tracer("repository/catalog").Start(ctx, "catalog.save_created")
	defer span.End()
	return r.db.WithTenant(ctx, product.TenantID, func(q *db.Queries) error {
		if _, err := q.InsertProduct(ctx, db.InsertProductParams{
			ID:          postgres.UUID(product.ID),
			TenantID:    postgres.UUID(product.TenantID),
			Sku:         product.SKU,
			Name:        product.Name,
			Description: product.Description,
			PriceCents:  product.PriceCents,
			Currency:    product.Currency,
		}); err != nil {
			return err
		}
		return q.InsertOutbox(ctx, db.InsertOutboxParams{
			ID:            postgres.UUID(event.ID),
			TenantID:      postgres.UUID(event.TenantID),
			AggregateType: event.AggregateType,
			AggregateID:   postgres.UUID(event.AggregateID),
			EventType:     event.Type,
			Payload:       event.Payload,
		})
	})
}

func (r *Products) Get(ctx context.Context, tenantID, id uuid.UUID) (catalogdomain.Product, error) {
	var out catalogdomain.Product
	err := r.db.WithTenant(ctx, tenantID, func(q *db.Queries) error {
		row, err := q.GetProduct(ctx, postgres.UUID(id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return catalogusecase.ErrNotFound
			}
			return err
		}
		out = mapProduct(row)
		return nil
	})
	return out, err
}

func (r *Products) List(ctx context.Context, tenantID uuid.UUID, limit int32) ([]catalogdomain.Product, error) {
	var out []catalogdomain.Product
	err := r.db.WithTenant(ctx, tenantID, func(q *db.Queries) error {
		rows, err := q.ListProducts(ctx, limit)
		if err != nil {
			return err
		}
		out = lo.Map(rows, func(row db.Product, _ int) catalogdomain.Product {
			return mapProduct(row)
		})
		return nil
	})
	return out, err
}

func mapProduct(row db.Product) catalogdomain.Product {
	return catalogdomain.Product{
		ID:          postgres.FromUUID(row.ID),
		TenantID:    postgres.FromUUID(row.TenantID),
		SKU:         row.Sku,
		Name:        row.Name,
		Description: row.Description,
		PriceCents:  row.PriceCents,
		Currency:    strings.TrimSpace(row.Currency),
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}
}
