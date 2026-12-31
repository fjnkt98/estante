package outbox

import (
	"context"

	"github.com/fjnkt98/estante/backend/internal/platform/postgres"
	"github.com/google/uuid"
)

type Store struct {
	db *postgres.DB
}

func NewStore(db *postgres.DB) *Store {
	return &Store{db: db}
}

func (s *Store) ListUnpublished(ctx context.Context, limit int32) ([]Record, error) {
	rows, err := s.db.Queries().ListUnpublishedOutbox(ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]Record, 0, len(rows))
	for _, row := range rows {
		out = append(out, Record{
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
