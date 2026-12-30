package catalog

import (
	"context"
	"errors"
	"testing"
	"time"

	catalogdomain "github.com/fjnkt98/estante/backend/internal/domain/catalog"
	"github.com/fjnkt98/estante/backend/internal/platform/clock"
	"github.com/fjnkt98/estante/backend/internal/platform/ids"
	"github.com/google/uuid"
)

type fakeRepo struct {
	saved   []catalogdomain.Product
	events  []catalogdomain.Event
	byID    map[uuid.UUID]catalogdomain.Product
	saveErr error
}

func (f *fakeRepo) SaveCreated(_ context.Context, product catalogdomain.Product, event catalogdomain.Event) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.saved = append(f.saved, product)
	f.events = append(f.events, event)
	if f.byID == nil {
		f.byID = map[uuid.UUID]catalogdomain.Product{}
	}
	f.byID[product.ID] = product
	return nil
}

func (f *fakeRepo) Get(_ context.Context, tenantID, id uuid.UUID) (catalogdomain.Product, error) {
	p, ok := f.byID[id]
	if !ok || p.TenantID != tenantID {
		return catalogdomain.Product{}, ErrNotFound
	}
	return p, nil
}

func (f *fakeRepo) List(_ context.Context, tenantID uuid.UUID, limit int32) ([]catalogdomain.Product, error) {
	var out []catalogdomain.Product
	for _, p := range f.saved {
		if p.TenantID == tenantID {
			out = append(out, p)
		}
		if int32(len(out)) == limit {
			break
		}
	}
	return out, nil
}

type seqIDs struct {
	ids []uuid.UUID
	i   int
}

func (s *seqIDs) New() uuid.UUID {
	id := s.ids[s.i]
	s.i++
	return id
}

func TestCreateProductPersistsProductAndEvent(t *testing.T) {
	repo := &fakeRepo{}
	productID := uuid.MustParse("0193e8a0-0000-7000-8000-000000000011")
	eventID := uuid.MustParse("0193e8a0-0000-7000-8000-000000000012")
	tenant := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa")
	now := time.Date(2026, 12, 30, 15, 0, 0, 0, time.UTC)
	uc := New(repo, clock.Fixed{T: now}, &seqIDs{ids: []uuid.UUID{productID, eventID}})

	got, err := uc.CreateProduct(context.Background(), CreateProductCommand{
		TenantID:   tenant,
		SKU:        "sku-1",
		Name:       "shelf",
		PriceCents: 500,
		Currency:   "JPY",
	})
	if err != nil {
		t.Fatalf("CreateProduct: %v", err)
	}
	if got.ID != productID {
		t.Fatalf("id = %s", got.ID)
	}
	if len(repo.saved) != 1 || len(repo.events) != 1 {
		t.Fatalf("saved=%d events=%d", len(repo.saved), len(repo.events))
	}
	if repo.events[0].Type != "product.created" {
		t.Fatalf("event type = %s", repo.events[0].Type)
	}
}

func TestCreateProductDoesNotSaveInvalidInput(t *testing.T) {
	repo := &fakeRepo{}
	uc := New(repo, clock.Fixed{T: time.Date(2026, 12, 30, 15, 0, 0, 0, time.UTC)}, ids.Fixed{ID: uuid.MustParse("0193e8a0-0000-7000-8000-000000000011")})
	_, err := uc.CreateProduct(context.Background(), CreateProductCommand{
		TenantID:   uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa"),
		SKU:        "",
		Name:       "shelf",
		PriceCents: 500,
		Currency:   "JPY",
	})
	if !errors.Is(err, catalogdomain.ErrInvalidSKU) {
		t.Fatalf("err = %v", err)
	}
	if len(repo.saved) != 0 {
		t.Fatalf("saved invalid product")
	}
}

func TestGetProductHidesOtherTenant(t *testing.T) {
	repo := &fakeRepo{}
	productID := uuid.MustParse("0193e8a0-0000-7000-8000-000000000011")
	eventID := uuid.MustParse("0193e8a0-0000-7000-8000-000000000012")
	tenantA := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa")
	tenantB := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000bb")
	uc := New(repo, clock.Fixed{T: time.Date(2026, 12, 30, 15, 0, 0, 0, time.UTC)}, &seqIDs{ids: []uuid.UUID{productID, eventID}})
	if _, err := uc.CreateProduct(context.Background(), CreateProductCommand{
		TenantID: tenantA, SKU: "sku-1", Name: "shelf", PriceCents: 1, Currency: "JPY",
	}); err != nil {
		t.Fatal(err)
	}
	_, err := uc.GetProduct(context.Background(), tenantB, productID)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}
