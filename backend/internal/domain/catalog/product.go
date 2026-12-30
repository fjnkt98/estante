package catalog

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	ErrInvalidSKU      = errors.New("invalid sku")
	ErrInvalidName     = errors.New("invalid name")
	ErrInvalidPrice    = errors.New("invalid price")
	ErrInvalidCurrency = errors.New("invalid currency")
	ErrInvalidProduct  = errors.New("invalid product")
)

type Product struct {
	ID          uuid.UUID
	TenantID    uuid.UUID
	SKU         string
	Name        string
	Description string
	PriceCents  int64
	Currency    string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type NewProductInput struct {
	ID          uuid.UUID
	TenantID    uuid.UUID
	SKU         string
	Name        string
	Description string
	PriceCents  int64
	Currency    string
	Now         time.Time
}

func NewProduct(in NewProductInput) (Product, error) {
	sku := strings.TrimSpace(in.SKU)
	name := strings.TrimSpace(in.Name)
	currency := strings.ToUpper(strings.TrimSpace(in.Currency))
	if in.ID == uuid.Nil || in.TenantID == uuid.Nil {
		return Product{}, fmt.Errorf("%w: missing id", ErrInvalidProduct)
	}
	if sku == "" || utf8.RuneCountInString(sku) > 64 {
		return Product{}, ErrInvalidSKU
	}
	if name == "" || utf8.RuneCountInString(name) > 200 {
		return Product{}, ErrInvalidName
	}
	if utf8.RuneCountInString(in.Description) > 4000 {
		return Product{}, fmt.Errorf("%w: description too long", ErrInvalidProduct)
	}
	if in.PriceCents < 0 {
		return Product{}, ErrInvalidPrice
	}
	if len(currency) != 3 {
		return Product{}, ErrInvalidCurrency
	}
	if in.Now.IsZero() {
		return Product{}, fmt.Errorf("%w: missing timestamp", ErrInvalidProduct)
	}
	return Product{
		ID:          in.ID,
		TenantID:    in.TenantID,
		SKU:         sku,
		Name:        name,
		Description: in.Description,
		PriceCents:  in.PriceCents,
		Currency:    currency,
		CreatedAt:   in.Now,
		UpdatedAt:   in.Now,
	}, nil
}

type Event struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	AggregateType string
	AggregateID   uuid.UUID
	Type          string
	Payload       []byte
	OccurredAt    time.Time
}

func ProductCreated(eventID uuid.UUID, product Product, payload []byte) (Event, error) {
	if eventID == uuid.Nil {
		return Event{}, fmt.Errorf("%w: missing event id", ErrInvalidProduct)
	}
	return Event{
		ID:            eventID,
		TenantID:      product.TenantID,
		AggregateType: "product",
		AggregateID:   product.ID,
		Type:          "product.created",
		Payload:       payload,
		OccurredAt:    product.CreatedAt,
	}, nil
}
