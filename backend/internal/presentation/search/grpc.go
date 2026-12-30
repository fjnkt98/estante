package search

import (
	"context"

	catalogv1 "github.com/fjnkt98/estante/api/gen/go/estante/catalog/v1"
	searchv1 "github.com/fjnkt98/estante/api/gen/go/estante/search/v1"
	catalogdomain "github.com/fjnkt98/estante/backend/internal/domain/catalog"
	"github.com/fjnkt98/estante/backend/internal/platform/auth"
	searchusecase "github.com/fjnkt98/estante/backend/internal/usecase/search"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type SearchServer struct {
	searchv1.UnimplementedSearchServiceServer
	uc *searchusecase.Search
}

func NewSearchServer(uc *searchusecase.Search) *SearchServer {
	return &SearchServer{uc: uc}
}

func (s *SearchServer) SearchProducts(ctx context.Context, req *searchv1.SearchProductsRequest) (*searchv1.SearchProductsResponse, error) {
	p, err := auth.RequirePrincipal(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}
	if err := auth.RequireRead(p); err != nil {
		return nil, status.Error(codes.PermissionDenied, err.Error())
	}
	if p.TenantID == uuid.Nil {
		return nil, status.Error(codes.InvalidArgument, "tenant is required")
	}
	products, err := s.uc.SearchProducts(ctx, p.TenantID, req.GetQuery(), req.GetPageSize())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "search: %v", err)
	}
	out := lo.Map(products, func(product catalogdomain.Product, _ int) *catalogv1.Product {
		return toProto(product)
	})
	return &searchv1.SearchProductsResponse{Products: out}, nil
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
