package console

import (
	"context"

	consoledomain "github.com/fjnkt98/estante/backend/internal/domain/console"
)

type MembershipRepository interface {
	ListBySubject(ctx context.Context, subject string) ([]consoledomain.Membership, error)
}

type Console struct {
	repo MembershipRepository
}

func New(repo MembershipRepository) *Console {
	return &Console{repo: repo}
}

type Me struct {
	Subject     string
	Memberships []consoledomain.Membership
}

func (c *Console) GetMe(ctx context.Context, subject string) (Me, error) {
	memberships, err := c.repo.ListBySubject(ctx, subject)
	if err != nil {
		return Me{}, err
	}
	return Me{Subject: subject, Memberships: memberships}, nil
}
