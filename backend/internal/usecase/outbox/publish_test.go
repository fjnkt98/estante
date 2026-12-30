package outbox

import (
	"context"
	"testing"

	outboxdomain "github.com/fjnkt98/estante/backend/internal/domain/outbox"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeStore struct {
	records   []outboxdomain.Record
	published []uuid.UUID
}

func (f *fakeStore) ListUnpublished(context.Context, int32) ([]outboxdomain.Record, error) {
	return f.records, nil
}

func (f *fakeStore) MarkPublished(_ context.Context, id uuid.UUID) error {
	f.published = append(f.published, id)
	return nil
}

type fakePublisher struct {
	got []outboxdomain.Record
}

func (f *fakePublisher) Publish(_ context.Context, record outboxdomain.Record) error {
	f.got = append(f.got, record)
	return nil
}

func TestRunOncePublishesThenMarks(t *testing.T) {
	id := uuid.MustParse("0193e8a0-0000-7000-8000-000000000021")
	store := &fakeStore{records: []outboxdomain.Record{{ID: id, EventType: "product.created"}}}
	pub := &fakePublisher{}
	n, err := NewPublishPending(store, pub).RunOnce(context.Background(), 10)
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	require.Len(t, pub.got, 1)
	require.Len(t, store.published, 1)
	assert.Equal(t, id, store.published[0])
}
