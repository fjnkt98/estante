package tenancy

import (
	"context"

	tenancyv1 "github.com/fjnkt98/estante/api/gen/go/tenancy/v1"
	tenancydomain "github.com/fjnkt98/estante/backend/internal/domain/tenancy"
	"github.com/fjnkt98/estante/backend/internal/platform/auth"
	tenancyusecase "github.com/fjnkt98/estante/backend/internal/usecase/tenancy"
	"github.com/samber/lo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type TenancyServer struct {
	tenancyv1.UnimplementedTenancyServiceServer
	uc *tenancyusecase.Tenancy
}

func NewTenancyServer(uc *tenancyusecase.Tenancy) *TenancyServer {
	return &TenancyServer{uc: uc}
}

func (s *TenancyServer) GetMe(ctx context.Context, _ *tenancyv1.GetMeRequest) (*tenancyv1.GetMeResponse, error) {
	p, err := auth.RequirePrincipal(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}
	if err := auth.Allow(p, auth.ActionTenancyGetMe); err != nil {
		return nil, status.Error(codes.PermissionDenied, err.Error())
	}
	me, err := s.uc.GetMe(ctx, p.Subject)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "tenancy: %v", err)
	}
	memberships := lo.Map(me.Memberships, func(m tenancydomain.Membership, _ int) *tenancyv1.Membership {
		return &tenancyv1.Membership{
			TenantId:   m.TenantID.String(),
			TenantSlug: m.TenantSlug,
			TenantName: m.TenantName,
			Role:       m.Role,
		}
	})
	return &tenancyv1.GetMeResponse{Subject: me.Subject, Memberships: memberships}, nil
}
