package console

import (
	"context"

	consolev1 "github.com/fjnkt98/estante/api/gen/go/estante/console/v1"
	consoledomain "github.com/fjnkt98/estante/backend/internal/domain/console"
	"github.com/fjnkt98/estante/backend/internal/platform/auth"
	consoleusecase "github.com/fjnkt98/estante/backend/internal/usecase/console"
	"github.com/samber/lo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ConsoleServer struct {
	consolev1.UnimplementedConsoleServiceServer
	uc *consoleusecase.Console
}

func NewConsoleServer(uc *consoleusecase.Console) *ConsoleServer {
	return &ConsoleServer{uc: uc}
}

func (s *ConsoleServer) GetMe(ctx context.Context, _ *consolev1.GetMeRequest) (*consolev1.GetMeResponse, error) {
	p, err := auth.RequirePrincipal(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}
	if p.Kind != auth.KindUser {
		return nil, status.Error(codes.PermissionDenied, "console users only")
	}
	me, err := s.uc.GetMe(ctx, p.Subject)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "console: %v", err)
	}
	memberships := lo.Map(me.Memberships, func(m consoledomain.Membership, _ int) *consolev1.Membership {
		return &consolev1.Membership{
			TenantId:   m.TenantID.String(),
			TenantSlug: m.TenantSlug,
			TenantName: m.TenantName,
			Role:       m.Role,
		}
	})
	return &consolev1.GetMeResponse{Subject: me.Subject, Memberships: memberships}, nil
}
