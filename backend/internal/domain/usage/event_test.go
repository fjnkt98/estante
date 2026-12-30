package usage

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestBillableDefaultsToSuccessfulRequests(t *testing.T) {
	event := NewEvent(
		uuid.MustParse("0193e8a0-0000-7000-8000-000000000031"),
		uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa"),
		"/estante.catalog.v1.CatalogService/CreateProduct",
		"OK",
		time.Date(2026, 12, 30, 17, 0, 0, 0, time.UTC),
	)
	assert.True(t, Billable(event, DefaultPolicy()))
	event.Status = "InvalidArgument"
	assert.False(t, Billable(event, DefaultPolicy()))
}

func TestBillablePolicyCanIncludeFailures(t *testing.T) {
	event := NewEvent(
		uuid.MustParse("0193e8a0-0000-7000-8000-000000000031"),
		uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa"),
		"/estante.catalog.v1.CatalogService/GetProduct",
		"NotFound",
		time.Date(2026, 12, 30, 17, 0, 0, 0, time.UTC),
	)
	assert.True(t, Billable(event, Policy{BillSuccessfulOnly: false}))
}

func TestWindowStartTruncatesToHour(t *testing.T) {
	got := WindowStart(time.Date(2026, 12, 30, 17, 42, 9, 0, time.UTC), time.Hour)
	want := time.Date(2026, 12, 30, 17, 0, 0, 0, time.UTC)
	assert.True(t, got.Equal(want))
}
