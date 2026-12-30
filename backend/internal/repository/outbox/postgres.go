package outbox

import (
	"context"

	outboxdomain "github.com/fjnkt98/estante/backend/internal/domain/outbox"
	"github.com/fjnkt98/estante/backend/internal/platform/postgres"
	"github.com/google/uuid"
)

type Store struct {
	db *postgres.DB
}

func NewStore(db *postgres.DB) *Store {
	return &Store{db: db}
}

func (s *Store) ListUnpublished(ctx context.Context, limit int32) ([]outboxdomain.Record, error) {
	rows, err := s.db.Queries().ListUnpublishedOutbox(ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]outboxdomain.Record, 0, len(rows))
	for _, row := range rows {
		out = append(out, outboxdomain.Record{
			ID:            postgres.FromUUID(row.ID),
			TenantID:      postgres.FromUUID(row.TenantID),
			AggregateType: row.AggregateType,
			AggregateID:   postgres.FromUUID(row.AggregateID),
			EventType:     row.EventType,
			Payload:       row.Payload,
			CreatedAt:     row.CreatedAt.Time,
		})
	}
	return out, nil
}

func (s *Store) MarkPublished(ctx context.Context, id uuid.UUID) error {
	return s.db.Queries().MarkOutboxPublished(ctx, postgres.UUID(id))
}
