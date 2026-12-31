package tenancy

import (
	"context"

	tenancydomain "github.com/fjnkt98/estante/backend/internal/domain/tenancy"
)

type MembershipRepository interface {
	ListBySubject(ctx context.Context, subject string) ([]tenancydomain.Membership, error)
}

type Tenancy struct {
	repo MembershipRepository
}

func New(repo MembershipRepository) *Tenancy {
	return &Tenancy{repo: repo}
}

type Me struct {
	Subject     string
	Memberships []tenancydomain.Membership
}

func (c *Tenancy) GetMe(ctx context.Context, subject string) (Me, error) {
	memberships, err := c.repo.ListBySubject(ctx, subject)
	if err != nil {
		return Me{}, err
	}
	return Me{Subject: subject, Memberships: memberships}, nil
}
