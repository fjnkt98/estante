package tenancy

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeName(t *testing.T) {
	got, err := NormalizeName("  Acme Shop  ")
	require.NoError(t, err)
	assert.Equal(t, "Acme Shop", got)

	_, err = NormalizeName("   ")
	require.ErrorIs(t, err, ErrInvalidName)
}

func TestSlugFromName(t *testing.T) {
	assert.Equal(t, "acme-shop", SlugFromName("Acme Shop"))
	assert.Equal(t, "", SlugFromName("棚"))
	assert.Equal(t, "acme", SlugFromName("Acme!!!"))
}

func TestFallbackSlug(t *testing.T) {
	id := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa")
	assert.Equal(t, "t0193e8a0", FallbackSlug(id))
}

func TestSlugCandidate(t *testing.T) {
	assert.Equal(t, "acme", SlugCandidate("acme", 1))
	assert.Equal(t, "acme-2", SlugCandidate("acme", 2))
}
