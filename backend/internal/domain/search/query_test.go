package search

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeQueryTrimsAndCaps(t *testing.T) {
	assert.Equal(t, "棚", NormalizeQuery("  棚  "))
	long := make([]rune, 250)
	for i := range long {
		long[i] = 'a'
	}
	assert.Equal(t, 200, utf8Len(NormalizeQuery(string(long))))
}

func TestNormalizePageSizeDefaultsAndCaps(t *testing.T) {
	assert.Equal(t, int32(20), NormalizePageSize(0))
	assert.Equal(t, int32(100), NormalizePageSize(500))
}

func utf8Len(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}
