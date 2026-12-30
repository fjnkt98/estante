package search

import "testing"

func TestNormalizeQueryTrimsAndCaps(t *testing.T) {
	if got := NormalizeQuery("  棚  "); got != "棚" {
		t.Fatalf("got %q", got)
	}
	long := make([]rune, 250)
	for i := range long {
		long[i] = 'a'
	}
	if got := NormalizeQuery(string(long)); utf8Len(got) != 200 {
		t.Fatalf("len = %d", utf8Len(got))
	}
}

func TestNormalizePageSizeDefaultsAndCaps(t *testing.T) {
	if got := NormalizePageSize(0); got != 20 {
		t.Fatalf("got %d", got)
	}
	if got := NormalizePageSize(500); got != 100 {
		t.Fatalf("got %d", got)
	}
}

func utf8Len(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}
