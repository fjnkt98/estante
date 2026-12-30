package search

import (
	"context"
	"strings"

	"github.com/fjnkt98/estante/backend/internal/db"
	catalogdomain "github.com/fjnkt98/estante/backend/internal/domain/catalog"
	"github.com/fjnkt98/estante/backend/internal/platform/postgres"
	"github.com/google/uuid"
)

type Products struct {
	db *postgres.DB
}

func NewProducts(db *postgres.DB) *Products {
	return &Products{db: db}
}

func (r *Products) Search(ctx context.Context, tenantID uuid.UUID, query string, limit int32) ([]catalogdomain.Product, error) {
	var out []catalogdomain.Product
	err := r.db.WithTenant(ctx, tenantID, func(q *db.Queries) error {
		rows, err := q.SearchProducts(ctx, db.SearchProductsParams{Column1: query, Limit: limit})
		if err != nil {
			return err
		}
		out = make([]catalogdomain.Product, 0, len(rows))
		for _, row := range rows {
			out = append(out, catalogdomain.Product{
				ID:          postgres.FromUUID(row.ID),
				TenantID:    postgres.FromUUID(row.TenantID),
				SKU:         row.Sku,
				Name:        row.Name,
				Description: row.Description,
				PriceCents:  row.PriceCents,
				Currency:    strings.TrimSpace(row.Currency),
				CreatedAt:   row.CreatedAt.Time,
				UpdatedAt:   row.UpdatedAt.Time,
			})
		}
		return nil
	})
	return out, err
}
