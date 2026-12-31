package billing

import (
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID         uuid.UUID
	TenantID   uuid.UUID
	RPC        string
	Status     string
	OccurredAt time.Time
}

type Policy struct {
	BillSuccessfulOnly bool
}

func DefaultPolicy() Policy {
	return Policy{BillSuccessfulOnly: true}
}

func NewEvent(id, tenantID uuid.UUID, rpc, status string, occurredAt time.Time) Event {
	return Event{
		ID:         id,
		TenantID:   tenantID,
		RPC:        rpc,
		Status:     status,
		OccurredAt: occurredAt,
	}
}

func Billable(event Event, policy Policy) bool {
	if event.TenantID == uuid.Nil || event.RPC == "" || event.ID == uuid.Nil {
		return false
	}
	if policy.BillSuccessfulOnly {
		return event.Status == "OK"
	}
	return true
}

func WindowStart(occurredAt time.Time, window time.Duration) time.Time {
	if window <= 0 {
		window = time.Hour
	}
	return occurredAt.UTC().Truncate(window)
}
