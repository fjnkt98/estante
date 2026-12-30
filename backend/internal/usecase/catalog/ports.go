package catalog

import (
	"context"

	catalogdomain "github.com/fjnkt98/estante/backend/internal/domain/catalog"
	"github.com/google/uuid"
)

type ProductRepository interface {
	SaveCreated(ctx context.Context, product catalogdomain.Product, event catalogdomain.Event) error
	Get(ctx context.Context, tenantID, id uuid.UUID) (catalogdomain.Product, error)
	List(ctx context.Context, tenantID uuid.UUID, limit int32) ([]catalogdomain.Product, error)
}
