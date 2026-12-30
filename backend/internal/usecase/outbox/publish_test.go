package outbox

import (
	"context"
	"testing"

	outboxdomain "github.com/fjnkt98/estante/backend/internal/domain/outbox"
	"github.com/google/uuid"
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
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 || len(pub.got) != 1 || len(store.published) != 1 || store.published[0] != id {
		t.Fatalf("n=%d published=%v marked=%v", n, pub.got, store.published)
	}
}
