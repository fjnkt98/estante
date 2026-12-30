package console

import (
	"context"
	"testing"

	consoledomain "github.com/fjnkt98/estante/backend/internal/domain/console"
	"github.com/google/uuid"
)

type fakeRepo struct {
	rows []consoledomain.Membership
}

func (f fakeRepo) ListBySubject(_ context.Context, subject string) ([]consoledomain.Membership, error) {
	if subject != "user-1" {
		return nil, nil
	}
	return f.rows, nil
}

func TestGetMeReturnsMemberships(t *testing.T) {
	uc := New(fakeRepo{rows: []consoledomain.Membership{{
		TenantID:   uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa"),
		TenantSlug: "acme",
		TenantName: "Acme",
		Role:       "owner",
	}}})
	got, err := uc.GetMe(context.Background(), "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Subject != "user-1" || len(got.Memberships) != 1 || got.Memberships[0].TenantSlug != "acme" {
		t.Fatalf("got %#v", got)
	}
}
