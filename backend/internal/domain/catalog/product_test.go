package catalog

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewProductAcceptsValidInput(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	id := uuid.MustParse("0193e8a0-0000-7000-8000-000000000001")
	tenant := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa")

	got, err := NewProduct(NewProductInput{
		ID:         id,
		TenantID:   tenant,
		SKU:        " sku-1 ",
		Name:       " 棚 ",
		PriceCents: 1200,
		Currency:   "jpy",
		Now:        now,
	})
	require.NoError(t, err)
	assert.Equal(t, "sku-1", got.SKU)
	assert.Equal(t, "棚", got.Name)
	assert.Equal(t, "JPY", got.Currency)
	assert.True(t, got.CreatedAt.Equal(now))
	assert.True(t, got.UpdatedAt.Equal(now))
}

func TestNewProductRejectsEmptySKU(t *testing.T) {
	_, err := NewProduct(NewProductInput{
		ID:         uuid.MustParse("0193e8a0-0000-7000-8000-000000000001"),
		TenantID:   uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa"),
		SKU:        " ",
		Name:       "shelf",
		PriceCents: 1,
		Currency:   "JPY",
		Now:        time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC),
	})
	require.ErrorIs(t, err, ErrInvalidSKU)
}

func TestProductCreatedRequiresEventID(t *testing.T) {
	product, err := NewProduct(NewProductInput{
		ID:         uuid.MustParse("0193e8a0-0000-7000-8000-000000000001"),
		TenantID:   uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa"),
		SKU:        "sku-1",
		Name:       "shelf",
		PriceCents: 1,
		Currency:   "JPY",
		Now:        time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC),
	})
	require.NoError(t, err)
	_, err = ProductCreated(uuid.Nil, product, []byte(`{}`))
	require.ErrorIs(t, err, ErrInvalidProduct)
}
