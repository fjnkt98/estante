package tenancy

import (
	"context"
	"testing"

	tenancydomain "github.com/fjnkt98/estante/backend/internal/domain/tenancy"
	"github.com/fjnkt98/estante/backend/internal/platform/postgres"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateTenantAndProject(t *testing.T) {
	db, err := postgres.Open(context.Background(), "postgres://estante:estante@localhost:5432/estante?sslmode=disable")
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	t.Cleanup(db.Close)

	repo := NewMemberships(db)
	tenantID := uuid.Must(uuid.NewV7())
	projectID := uuid.Must(uuid.NewV7())
	slug := "onboard-" + tenantID.String()
	subject := "onboard-" + tenantID.String()

	require.NoError(t, repo.CreateTenant(context.Background(), tenantID, slug, "Onboard Shop", subject))
	exists, err := repo.SlugExists(context.Background(), slug)
	require.NoError(t, err)
	assert.True(t, exists)

	require.NoError(t, repo.CreateProject(context.Background(), tenancydomain.Project{
		ID:       projectID,
		TenantID: tenantID,
		Kind:     "development",
		Language: "ja",
		Currency: "JPY",
	}))

	memberships, err := repo.ListBySubject(context.Background(), subject)
	require.NoError(t, err)
	require.Len(t, memberships, 1)
	assert.Equal(t, tenantID, memberships[0].TenantID)
	assert.Equal(t, "owner", memberships[0].Role)
	require.Len(t, memberships[0].Projects, 1)
	assert.Equal(t, projectID, memberships[0].Projects[0].ID)
	assert.Equal(t, "development", memberships[0].Projects[0].Kind)
}
