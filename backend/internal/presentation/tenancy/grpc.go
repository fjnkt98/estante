package tenancy

import (
	"context"
	"errors"

	tenancyv1 "github.com/fjnkt98/estante/api/gen/go/tenancy/v1"
	tenancydomain "github.com/fjnkt98/estante/backend/internal/domain/tenancy"
	"github.com/fjnkt98/estante/backend/internal/platform/auth"
	tenancyusecase "github.com/fjnkt98/estante/backend/internal/usecase/tenancy"
	"github.com/google/uuid"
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
			Projects: lo.Map(m.Projects, func(project tenancydomain.Project, _ int) *tenancyv1.Project {
				return &tenancyv1.Project{
					Id:       project.ID.String(),
					Kind:     project.Kind,
					Language: project.Language,
					Currency: project.Currency,
				}
			}),
		}
	})
	return &tenancyv1.GetMeResponse{Subject: me.Subject, Memberships: memberships}, nil
}

func (s *TenancyServer) CreateTenant(ctx context.Context, req *tenancyv1.CreateTenantRequest) (*tenancyv1.CreateTenantResponse, error) {
	p, err := auth.RequirePrincipal(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}
	if err := auth.Allow(p, auth.ActionTenancyCreateTenant); err != nil {
		return nil, status.Error(codes.PermissionDenied, err.Error())
	}
	created, err := s.uc.CreateTenant(ctx, p.Subject, req.GetName())
	if err != nil {
		return nil, mapTenancyError(err)
	}
	return &tenancyv1.CreateTenantResponse{
		TenantId:   created.ID.String(),
		TenantSlug: created.Slug,
		TenantName: created.Name,
		Role:       created.Role,
	}, nil
}

func (s *TenancyServer) CreateProject(ctx context.Context, req *tenancyv1.CreateProjectRequest) (*tenancyv1.Project, error) {
	p, err := auth.RequirePrincipal(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}
	if err := auth.Allow(p, auth.ActionProjectCreate); err != nil {
		return nil, status.Error(codes.PermissionDenied, err.Error())
	}
	if p.TenantID == uuid.Nil {
		return nil, status.Error(codes.InvalidArgument, "tenant is required")
	}
	project, err := s.uc.CreateProject(ctx, p.TenantID, req.GetKind(), req.GetLanguage(), req.GetCurrency())
	if err != nil {
		return nil, mapTenancyError(err)
	}
	return &tenancyv1.Project{
		Id:       project.ID.String(),
		Kind:     project.Kind,
		Language: project.Language,
		Currency: project.Currency,
	}, nil
}

func mapTenancyError(err error) error {
	switch {
	case errors.Is(err, tenancydomain.ErrInvalidName), errors.Is(err, tenancydomain.ErrInvalidProject):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, tenancyusecase.ErrSlugExhausted):
		return status.Error(codes.AlreadyExists, err.Error())
	default:
		return status.Errorf(codes.Internal, "tenancy: %v", err)
	}
}
