package search

import (
	"context"
	"fmt"

	catalogdomain "github.com/fjnkt98/estante/backend/internal/domain/catalog"
	searchdomain "github.com/fjnkt98/estante/backend/internal/domain/search"
	"github.com/google/uuid"
)

type ProductFinder interface {
	Search(ctx context.Context, tenantID uuid.UUID, query string, limit int32) ([]catalogdomain.Product, error)
}

type Search struct {
	finder ProductFinder
}

func New(finder ProductFinder) *Search {
	return &Search{finder: finder}
}

func (s *Search) SearchProducts(ctx context.Context, tenantID uuid.UUID, query string, pageSize int32) ([]catalogdomain.Product, error) {
	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("missing tenant")
	}
	return s.finder.Search(ctx, tenantID, searchdomain.NormalizeQuery(query), searchdomain.NormalizePageSize(pageSize))
}
