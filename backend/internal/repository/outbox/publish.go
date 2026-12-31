package outbox

import (
	"context"

	"github.com/google/uuid"
)

type RecordStore interface {
	ListUnpublished(ctx context.Context, limit int32) ([]Record, error)
	MarkPublished(ctx context.Context, id uuid.UUID) error
}

type Publisher interface {
	Publish(ctx context.Context, record Record) error
}

type PublishPending struct {
	store     RecordStore
	publisher Publisher
}

func NewPublishPending(store RecordStore, publisher Publisher) *PublishPending {
	return &PublishPending{store: store, publisher: publisher}
}

func (u *PublishPending) RunOnce(ctx context.Context, limit int32) (int, error) {
	records, err := u.store.ListUnpublished(ctx, limit)
	if err != nil {
		return 0, err
	}
	published := 0
	for _, record := range records {
		if err := u.publisher.Publish(ctx, record); err != nil {
			return published, err
		}
		if err := u.store.MarkPublished(ctx, record.ID); err != nil {
			return published, err
		}
		published++
	}
	return published, nil
}
