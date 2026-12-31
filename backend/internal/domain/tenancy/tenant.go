package tenancy

import (
	"errors"
	"strconv"
	"strings"
	"unicode"

	"github.com/google/uuid"
)

var ErrInvalidName = errors.New("invalid tenant name")

func NormalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 80 {
		return "", ErrInvalidName
	}
	return name, nil
}

func SlugFromName(name string) string {
	var b strings.Builder
	prevHyphen := false
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			prevHyphen = false
		case unicode.IsSpace(r) || r == '-' || r == '_':
			if b.Len() > 0 && !prevHyphen {
				b.WriteByte('-')
				prevHyphen = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func FallbackSlug(id uuid.UUID) string {
	hex := strings.ReplaceAll(id.String(), "-", "")
	return "t" + hex[:8]
}

func SlugCandidate(base string, n int) string {
	if n <= 1 {
		return base
	}
	return base + "-" + strconv.Itoa(n)
}
