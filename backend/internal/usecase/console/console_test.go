package console

import (
	"context"
	"testing"

	consoledomain "github.com/fjnkt98/estante/backend/internal/domain/console"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	require.NoError(t, err)
	assert.Equal(t, "user-1", got.Subject)
	require.Len(t, got.Memberships, 1)
	assert.Equal(t, "acme", got.Memberships[0].TenantSlug)
}
