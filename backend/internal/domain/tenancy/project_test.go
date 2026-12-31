package tenancy

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseProjectFields(t *testing.T) {
	kind, err := ParseKind("development")
	require.NoError(t, err)
	assert.Equal(t, "development", kind)

	_, err = ParseKind("staging")
	require.ErrorIs(t, err, ErrInvalidProject)

	language, err := ParseLanguage("ja")
	require.NoError(t, err)
	assert.Equal(t, "ja", language)

	_, err = ParseLanguage("fr")
	require.ErrorIs(t, err, ErrInvalidProject)

	currency, err := ParseCurrency("JPY")
	require.NoError(t, err)
	assert.Equal(t, "JPY", currency)

	_, err = ParseCurrency("EUR")
	require.ErrorIs(t, err, ErrInvalidProject)
}
