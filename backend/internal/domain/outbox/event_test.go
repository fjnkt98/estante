package outbox

import "testing"

func TestShouldPublishSkipsAlreadyPublished(t *testing.T) {
	if !ShouldPublish(false) {
		t.Fatal("unpublished record should publish")
	}
	if ShouldPublish(true) {
		t.Fatal("published record should not publish")
	}
}
