package catalog

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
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
	if err != nil {
		t.Fatalf("NewProduct: %v", err)
	}
	if got.SKU != "sku-1" {
		t.Fatalf("sku = %q", got.SKU)
	}
	if got.Name != "棚" {
		t.Fatalf("name = %q", got.Name)
	}
	if got.Currency != "JPY" {
		t.Fatalf("currency = %q", got.Currency)
	}
	if !got.CreatedAt.Equal(now) || !got.UpdatedAt.Equal(now) {
		t.Fatalf("timestamps = %v %v", got.CreatedAt, got.UpdatedAt)
	}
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
	if !errors.Is(err, ErrInvalidSKU) {
		t.Fatalf("err = %v", err)
	}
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
	if err != nil {
		t.Fatal(err)
	}
	_, err = ProductCreated(uuid.Nil, product, []byte(`{}`))
	if !errors.Is(err, ErrInvalidProduct) {
		t.Fatalf("err = %v", err)
	}
}
