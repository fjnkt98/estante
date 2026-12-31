package tenancy

import (
	"context"
	"testing"

	tenancydomain "github.com/fjnkt98/estante/backend/internal/domain/tenancy"
	"github.com/fjnkt98/estante/backend/internal/platform/ids"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeRepo struct {
	rows     []tenancydomain.Membership
	slugs    map[string]bool
	tenants  []CreatedTenant
	projects []tenancydomain.Project
	owner    string
}

func (f *fakeRepo) ListBySubject(_ context.Context, subject string) ([]tenancydomain.Membership, error) {
	if subject != "user-1" {
		return nil, nil
	}
	return f.rows, nil
}

func (f *fakeRepo) SlugExists(_ context.Context, slug string) (bool, error) {
	return f.slugs[slug], nil
}

func (f *fakeRepo) CreateTenant(_ context.Context, tenantID uuid.UUID, slug, name, ownerSub string) error {
	f.tenants = append(f.tenants, CreatedTenant{ID: tenantID, Slug: slug, Name: name, Role: "owner"})
	f.owner = ownerSub
	if f.slugs == nil {
		f.slugs = map[string]bool{}
	}
	f.slugs[slug] = true
	return nil
}

func (f *fakeRepo) CreateProject(_ context.Context, project tenancydomain.Project) error {
	f.projects = append(f.projects, project)
	return nil
}

func TestGetMeReturnsMemberships(t *testing.T) {
	uc := New(&fakeRepo{rows: []tenancydomain.Membership{{
		TenantID:   uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa"),
		TenantSlug: "acme",
		TenantName: "Acme",
		Role:       "owner",
	}}}, ids.Fixed{ID: uuid.MustParse("0193e8a0-0000-7000-8000-0000000000cc")})
	got, err := uc.GetMe(context.Background(), "user-1")
	require.NoError(t, err)
	assert.Equal(t, "user-1", got.Subject)
	require.Len(t, got.Memberships, 1)
	assert.Equal(t, "acme", got.Memberships[0].TenantSlug)
}

func TestCreateTenantUsesNameAndOwner(t *testing.T) {
	repo := &fakeRepo{}
	id := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000cc")
	uc := New(repo, ids.Fixed{ID: id})
	got, err := uc.CreateTenant(context.Background(), "user-1", " Acme Shop ")
	require.NoError(t, err)
	assert.Equal(t, id, got.ID)
	assert.Equal(t, "acme-shop", got.Slug)
	assert.Equal(t, "Acme Shop", got.Name)
	assert.Equal(t, "owner", got.Role)
	assert.Equal(t, "user-1", repo.owner)
}

func TestCreateTenantFallsBackWhenSlugIsEmpty(t *testing.T) {
	repo := &fakeRepo{}
	id := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000cc")
	uc := New(repo, ids.Fixed{ID: id})
	got, err := uc.CreateTenant(context.Background(), "user-1", "棚")
	require.NoError(t, err)
	assert.Equal(t, "t0193e8a0", got.Slug)
}

func TestCreateTenantAppendsSuffixOnCollision(t *testing.T) {
	repo := &fakeRepo{slugs: map[string]bool{"acme": true}}
	uc := New(repo, ids.Fixed{ID: uuid.MustParse("0193e8a0-0000-7000-8000-0000000000cc")})
	got, err := uc.CreateTenant(context.Background(), "user-1", "Acme")
	require.NoError(t, err)
	assert.Equal(t, "acme-2", got.Slug)
}

func TestCreateProjectStoresDevelopmentProject(t *testing.T) {
	repo := &fakeRepo{}
	id := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000dd")
	tenantID := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa")
	uc := New(repo, ids.Fixed{ID: id})
	got, err := uc.CreateProject(context.Background(), tenantID, "development", "ja", "JPY")
	require.NoError(t, err)
	assert.Equal(t, id, got.ID)
	assert.Equal(t, tenantID, got.TenantID)
	assert.Equal(t, "development", got.Kind)
	require.Len(t, repo.projects, 1)
}

func TestCreateProjectRejectsUnknownCurrency(t *testing.T) {
	uc := New(&fakeRepo{}, ids.Fixed{ID: uuid.MustParse("0193e8a0-0000-7000-8000-0000000000dd")})
	_, err := uc.CreateProject(context.Background(), uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa"), "development", "ja", "EUR")
	require.ErrorIs(t, err, tenancydomain.ErrInvalidProject)
}
