package search

import (
	"strings"
	"unicode/utf8"
)

func NormalizeQuery(raw string) string {
	q := strings.TrimSpace(raw)
	if utf8.RuneCountInString(q) > 200 {
		return string([]rune(q)[:200])
	}
	return q
}

func NormalizePageSize(pageSize int32) int32 {
	if pageSize <= 0 {
		return 20
	}
	if pageSize > 100 {
		return 100
	}
	return pageSize
}
