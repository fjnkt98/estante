package catalog

import (
	"context"
	"errors"

	catalogv1 "github.com/fjnkt98/estante/api/gen/go/catalog/v1"
	catalogdomain "github.com/fjnkt98/estante/backend/internal/domain/catalog"
	"github.com/fjnkt98/estante/backend/internal/platform/auth"
	catalogusecase "github.com/fjnkt98/estante/backend/internal/usecase/catalog"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type CatalogServer struct {
	catalogv1.UnimplementedCatalogServiceServer
	uc *catalogusecase.Catalog
}

func NewCatalogServer(uc *catalogusecase.Catalog) *CatalogServer {
	return &CatalogServer{uc: uc}
}

func (s *CatalogServer) CreateProduct(ctx context.Context, req *catalogv1.CreateProductRequest) (*catalogv1.Product, error) {
	p, err := auth.RequirePrincipal(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}
	if err := auth.Allow(p, auth.ActionCatalogWrite); err != nil {
		return nil, status.Error(codes.PermissionDenied, err.Error())
	}
	if p.TenantID == uuid.Nil {
		return nil, status.Error(codes.InvalidArgument, "tenant is required")
	}
	product, err := s.uc.CreateProduct(ctx, catalogusecase.CreateProductCommand{
		TenantID:    p.TenantID,
		SKU:         req.GetSku(),
		Name:        req.GetName(),
		Description: req.GetDescription(),
		PriceCents:  req.GetPriceCents(),
		Currency:    req.GetCurrency(),
	})
	if err != nil {
		return nil, mapError(err)
	}
	return toProto(product), nil
}

func (s *CatalogServer) GetProduct(ctx context.Context, req *catalogv1.GetProductRequest) (*catalogv1.Product, error) {
	p, err := auth.RequirePrincipal(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}
	if err := auth.Allow(p, auth.ActionCatalogRead); err != nil {
		return nil, status.Error(codes.PermissionDenied, err.Error())
	}
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid product id")
	}
	product, err := s.uc.GetProduct(ctx, p.TenantID, id)
	if err != nil {
		return nil, mapError(err)
	}
	return toProto(product), nil
}

func (s *CatalogServer) ListProducts(ctx context.Context, req *catalogv1.ListProductsRequest) (*catalogv1.ListProductsResponse, error) {
	p, err := auth.RequirePrincipal(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}
	if err := auth.Allow(p, auth.ActionCatalogRead); err != nil {
		return nil, status.Error(codes.PermissionDenied, err.Error())
	}
	products, err := s.uc.ListProducts(ctx, p.TenantID, req.GetPageSize())
	if err != nil {
		return nil, mapError(err)
	}
	out := lo.Map(products, func(product catalogdomain.Product, _ int) *catalogv1.Product {
		return toProto(product)
	})
	return &catalogv1.ListProductsResponse{Products: out}, nil
}

func toProto(p catalogdomain.Product) *catalogv1.Product {
	return &catalogv1.Product{
		Id:          p.ID.String(),
		Sku:         p.SKU,
		Name:        p.Name,
		Description: p.Description,
		PriceCents:  p.PriceCents,
		Currency:    p.Currency,
		CreatedAt:   timestamppb.New(p.CreatedAt),
		UpdatedAt:   timestamppb.New(p.UpdatedAt),
	}
}

func mapError(err error) error {
	switch {
	case errors.Is(err, catalogusecase.ErrNotFound):
		return status.Error(codes.NotFound, "product not found")
	case errors.Is(err, catalogdomain.ErrInvalidSKU), errors.Is(err, catalogdomain.ErrInvalidName), errors.Is(err, catalogdomain.ErrInvalidPrice), errors.Is(err, catalogdomain.ErrInvalidCurrency), errors.Is(err, catalogdomain.ErrInvalidProduct):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Errorf(codes.Internal, "catalog: %v", err)
	}
}
