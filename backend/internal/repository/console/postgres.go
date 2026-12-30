package console

import (
	"context"

	"github.com/fjnkt98/estante/backend/internal/db"
	consoledomain "github.com/fjnkt98/estante/backend/internal/domain/console"
	"github.com/fjnkt98/estante/backend/internal/platform/postgres"
	"github.com/samber/lo"
)

type Memberships struct {
	db *postgres.DB
}

func NewMemberships(db *postgres.DB) *Memberships {
	return &Memberships{db: db}
}

func (r *Memberships) ListBySubject(ctx context.Context, subject string) ([]consoledomain.Membership, error) {
	rows, err := r.db.Queries().ListMembershipsBySub(ctx, subject)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(row db.ListMembershipsBySubRow, _ int) consoledomain.Membership {
		return consoledomain.Membership{
			TenantID:   postgres.FromUUID(row.TenantID),
			TenantSlug: row.Slug,
			TenantName: row.Name,
			Role:       row.Role,
		}
	}), nil
}
