package catalog

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"

	catalogdomain "github.com/fjnkt98/estante/backend/internal/domain/catalog"
	"github.com/fjnkt98/estante/backend/internal/platform/clock"
	"github.com/fjnkt98/estante/backend/internal/platform/ids"
	"github.com/fjnkt98/estante/observability"
	"github.com/google/uuid"
)

var ErrNotFound = errors.New("product not found")

type Catalog struct {
	repo  ProductRepository
	clock clock.Clock
	ids   ids.Source
}

func New(repo ProductRepository, clk clock.Clock, idSrc ids.Source) *Catalog {
	return &Catalog{repo: repo, clock: clk, ids: idSrc}
}

type CreateProductCommand struct {
	TenantID    uuid.UUID
	SKU         string
	Name        string
	Description string
	PriceCents  int64
	Currency    string
}

func (c *Catalog) CreateProduct(ctx context.Context, cmd CreateProductCommand) (catalogdomain.Product, error) {
	ctx, span := observability.Tracer("usecase/catalog").Start(ctx, "catalog.create_product")
	defer span.End()
	product, err := catalogdomain.NewProduct(catalogdomain.NewProductInput{
		ID:          c.ids.New(),
		TenantID:    cmd.TenantID,
		SKU:         cmd.SKU,
		Name:        cmd.Name,
		Description: cmd.Description,
		PriceCents:  cmd.PriceCents,
		Currency:    cmd.Currency,
		Now:         c.clock.Now(),
	})
	if err != nil {
		return catalogdomain.Product{}, err
	}
	payload, err := json.Marshal(map[string]any{
		"id":         product.ID.String(),
		"tenantId":   product.TenantID.String(),
		"sku":        product.SKU,
		"name":       product.Name,
		"priceCents": product.PriceCents,
		"currency":   product.Currency,
	}, json.Deterministic(true), jsontext.EscapeForHTML(true), jsontext.EscapeForJS(true))
	if err != nil {
		return catalogdomain.Product{}, err
	}
	event, err := catalogdomain.ProductCreated(c.ids.New(), product, payload)
	if err != nil {
		return catalogdomain.Product{}, err
	}
	if err := c.repo.SaveCreated(ctx, product, event); err != nil {
		return catalogdomain.Product{}, err
	}
	return product, nil
}

func (c *Catalog) GetProduct(ctx context.Context, tenantID, id uuid.UUID) (catalogdomain.Product, error) {
	if tenantID == uuid.Nil || id == uuid.Nil {
		return catalogdomain.Product{}, fmt.Errorf("%w: missing id", catalogdomain.ErrInvalidProduct)
	}
	return c.repo.Get(ctx, tenantID, id)
}

func (c *Catalog) ListProducts(ctx context.Context, tenantID uuid.UUID, pageSize int32) ([]catalogdomain.Product, error) {
	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("%w: missing tenant", catalogdomain.ErrInvalidProduct)
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return c.repo.List(ctx, tenantID, pageSize)
}
