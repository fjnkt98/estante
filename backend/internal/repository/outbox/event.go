package outbox

import (
	"time"

	"github.com/google/uuid"
)

type Record struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	AggregateType string
	AggregateID   uuid.UUID
	EventType     string
	Payload       []byte
	CreatedAt     time.Time
}

func ShouldPublish(published bool) bool {
	return !published
}
