package outbox

import (
	"context"
	"log/slog"
)

type Indexer interface {
	Index(ctx context.Context, record Record) error
}

type Consume struct {
	indexer Indexer
	log     *slog.Logger
}

func NewConsume(indexer Indexer, log *slog.Logger) *Consume {
	return &Consume{indexer: indexer, log: log}
}

func (u *Consume) Handle(ctx context.Context, record Record) error {
	u.log.Info("consumed catalog event", "event_type", record.EventType, "aggregate_id", record.AggregateID.String(), "tenant_id", record.TenantID.String())
	if u.indexer == nil {
		return nil
	}
	return u.indexer.Index(ctx, record)
}
