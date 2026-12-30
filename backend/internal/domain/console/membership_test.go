package console

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestDefaultTenantOnlyWhenSingleMembership(t *testing.T) {
	a := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa")
	b := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000bb")
	_, ok := DefaultTenant(nil)
	assert.False(t, ok)
	got, ok := DefaultTenant([]Membership{{TenantID: a}})
	assert.True(t, ok)
	assert.Equal(t, a, got)
	_, ok = DefaultTenant([]Membership{{TenantID: a}, {TenantID: b}})
	assert.False(t, ok)
}

func TestCanSelectTenant(t *testing.T) {
	a := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa")
	assert.True(t, CanSelectTenant([]Membership{{TenantID: a}}, a))
	assert.False(t, CanSelectTenant([]Membership{{TenantID: a}}, uuid.MustParse("0193e8a0-0000-7000-8000-0000000000bb")))
}
