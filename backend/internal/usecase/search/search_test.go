package search

import (
	"context"
	"testing"

	catalogdomain "github.com/fjnkt98/estante/backend/internal/domain/catalog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeFinder struct {
	query string
	limit int32
}

func (f *fakeFinder) Search(_ context.Context, _ uuid.UUID, query string, limit int32) ([]catalogdomain.Product, error) {
	f.query = query
	f.limit = limit
	return []catalogdomain.Product{{Name: "hit"}}, nil
}

func TestSearchProductsNormalizesQuery(t *testing.T) {
	finder := &fakeFinder{}
	uc := New(finder)
	got, err := uc.SearchProducts(context.Background(), uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa"), "  shelf ", 0)
	require.NoError(t, err)
	assert.Equal(t, "shelf", finder.query)
	assert.Equal(t, int32(20), finder.limit)
	require.Len(t, got, 1)
	assert.Equal(t, "hit", got[0].Name)
}
