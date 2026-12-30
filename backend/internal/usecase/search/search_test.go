package search

import (
	"context"
	"testing"

	catalogdomain "github.com/fjnkt98/estante/backend/internal/domain/catalog"
	"github.com/google/uuid"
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
	if err != nil {
		t.Fatal(err)
	}
	if finder.query != "shelf" {
		t.Fatalf("query = %q", finder.query)
	}
	if finder.limit != 20 {
		t.Fatalf("limit = %d", finder.limit)
	}
	if len(got) != 1 || got[0].Name != "hit" {
		t.Fatalf("got %#v", got)
	}
}
