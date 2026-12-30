package usage

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestBillableDefaultsToSuccessfulRequests(t *testing.T) {
	event := NewEvent(
		uuid.MustParse("0193e8a0-0000-7000-8000-000000000031"),
		uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa"),
		"/estante.catalog.v1.CatalogService/CreateProduct",
		"OK",
		time.Date(2026, 12, 30, 17, 0, 0, 0, time.UTC),
	)
	if !Billable(event, DefaultPolicy()) {
		t.Fatal("successful request should be billable")
	}
	event.Status = "InvalidArgument"
	if Billable(event, DefaultPolicy()) {
		t.Fatal("failed request should not be billable by default")
	}
}

func TestBillablePolicyCanIncludeFailures(t *testing.T) {
	event := NewEvent(
		uuid.MustParse("0193e8a0-0000-7000-8000-000000000031"),
		uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa"),
		"/estante.catalog.v1.CatalogService/GetProduct",
		"NotFound",
		time.Date(2026, 12, 30, 17, 0, 0, 0, time.UTC),
	)
	if !Billable(event, Policy{BillSuccessfulOnly: false}) {
		t.Fatal("policy should be able to bill failed requests")
	}
}

func TestWindowStartTruncatesToHour(t *testing.T) {
	got := WindowStart(time.Date(2026, 12, 30, 17, 42, 9, 0, time.UTC), time.Hour)
	want := time.Date(2026, 12, 30, 17, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("got %v", got)
	}
}
