package console

import (
	"context"

	consoledomain "github.com/fjnkt98/estante/backend/internal/domain/console"
	"github.com/fjnkt98/estante/backend/internal/platform/postgres"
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
	out := make([]consoledomain.Membership, 0, len(rows))
	for _, row := range rows {
		out = append(out, consoledomain.Membership{
			TenantID:   postgres.FromUUID(row.TenantID),
			TenantSlug: row.Slug,
			TenantName: row.Name,
			Role:       row.Role,
		})
	}
	return out, nil
}
