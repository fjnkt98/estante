package tenancy

import (
	"context"

	"github.com/fjnkt98/estante/backend/internal/db"
	tenancydomain "github.com/fjnkt98/estante/backend/internal/domain/tenancy"
	"github.com/fjnkt98/estante/backend/internal/platform/postgres"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type Memberships struct {
	db *postgres.DB
}

func NewMemberships(db *postgres.DB) *Memberships {
	return &Memberships{db: db}
}

func (r *Memberships) ListBySubject(ctx context.Context, subject string) ([]tenancydomain.Membership, error) {
	rows, err := r.db.Queries().ListMembershipsBySub(ctx, subject)
	if err != nil {
		return nil, err
	}
	projects, err := r.db.Queries().ListProjectsBySub(ctx, subject)
	if err != nil {
		return nil, err
	}
	byTenant := lo.GroupBy(projects, func(row db.ListProjectsBySubRow) uuid.UUID {
		return postgres.FromUUID(row.TenantID)
	})
	return lo.Map(rows, func(row db.ListMembershipsBySubRow, _ int) tenancydomain.Membership {
		tenantID := postgres.FromUUID(row.TenantID)
		return tenancydomain.Membership{
			TenantID:   tenantID,
			TenantSlug: row.Slug,
			TenantName: row.Name,
			Role:       row.Role,
			Projects: lo.Map(byTenant[tenantID], func(project db.ListProjectsBySubRow, _ int) tenancydomain.Project {
				return tenancydomain.Project{
					ID:       postgres.FromUUID(project.ID),
					TenantID: tenantID,
					Kind:     project.Kind,
					Language: project.Language,
					Currency: project.Currency,
				}
			}),
		}
	}), nil
}

func (r *Memberships) SlugExists(ctx context.Context, slug string) (bool, error) {
	return r.db.Queries().TenantSlugExists(ctx, slug)
}

func (r *Memberships) CreateTenant(ctx context.Context, tenantID uuid.UUID, slug, name, ownerSub string) error {
	return r.db.InTx(ctx, func(q *db.Queries) error {
		if err := q.InsertTenant(ctx, db.InsertTenantParams{
			ID:   postgres.UUID(tenantID),
			Slug: slug,
			Name: name,
		}); err != nil {
			return err
		}
		return q.InsertMember(ctx, db.InsertMemberParams{
			TenantID: postgres.UUID(tenantID),
			UserSub:  ownerSub,
			Role:     "owner",
		})
	})
}

func (r *Memberships) CreateProject(ctx context.Context, project tenancydomain.Project) error {
	return r.db.Queries().InsertProject(ctx, db.InsertProjectParams{
		ID:       postgres.UUID(project.ID),
		TenantID: postgres.UUID(project.TenantID),
		Kind:     project.Kind,
		Language: project.Language,
		Currency: project.Currency,
	})
}
