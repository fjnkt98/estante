package catalog

import (
	"context"
	"testing"
	"time"

	catalogdomain "github.com/fjnkt98/estante/backend/internal/domain/catalog"
	"github.com/fjnkt98/estante/backend/internal/platform/clock"
	"github.com/fjnkt98/estante/backend/internal/platform/ids"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	matched := lo.Filter(f.saved, func(p catalogdomain.Product, _ int) bool {
		return p.TenantID == tenantID
	})
	if int32(len(matched)) > limit {
		matched = matched[:limit]
	}
	return matched, nil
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
	require.NoError(t, err)
	assert.Equal(t, productID, got.ID)
	require.Len(t, repo.saved, 1)
	require.Len(t, repo.events, 1)
	assert.Equal(t, "product.created", repo.events[0].Type)
	assert.Equal(t, `{"currency":"JPY","id":"0193e8a0-0000-7000-8000-000000000011","name":"shelf","priceCents":500,"sku":"sku-1","tenantId":"0193e8a0-0000-7000-8000-0000000000aa"}`, string(repo.events[0].Payload))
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
	require.ErrorIs(t, err, catalogdomain.ErrInvalidSKU)
	assert.Empty(t, repo.saved)
}

func TestGetProductHidesOtherTenant(t *testing.T) {
	repo := &fakeRepo{}
	productID := uuid.MustParse("0193e8a0-0000-7000-8000-000000000011")
	eventID := uuid.MustParse("0193e8a0-0000-7000-8000-000000000012")
	tenantA := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa")
	tenantB := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000bb")
	uc := New(repo, clock.Fixed{T: time.Date(2026, 12, 30, 15, 0, 0, 0, time.UTC)}, &seqIDs{ids: []uuid.UUID{productID, eventID}})
	_, err := uc.CreateProduct(context.Background(), CreateProductCommand{
		TenantID: tenantA, SKU: "sku-1", Name: "shelf", PriceCents: 1, Currency: "JPY",
	})
	require.NoError(t, err)
	_, err = uc.GetProduct(context.Background(), tenantB, productID)
	require.ErrorIs(t, err, ErrNotFound)
}
