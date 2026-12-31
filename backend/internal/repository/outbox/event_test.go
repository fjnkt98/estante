package outbox

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestShouldPublishSkipsAlreadyPublished(t *testing.T) {
	assert.True(t, ShouldPublish(false))
	assert.False(t, ShouldPublish(true))
}
