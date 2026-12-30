package console

import (
	"testing"

	"github.com/google/uuid"
)

func TestDefaultTenantOnlyWhenSingleMembership(t *testing.T) {
	a := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa")
	b := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000bb")
	if _, ok := DefaultTenant(nil); ok {
		t.Fatal("expected no default")
	}
	got, ok := DefaultTenant([]Membership{{TenantID: a}})
	if !ok || got != a {
		t.Fatalf("got %s %v", got, ok)
	}
	if _, ok := DefaultTenant([]Membership{{TenantID: a}, {TenantID: b}}); ok {
		t.Fatal("expected no default for two memberships")
	}
}

func TestCanSelectTenant(t *testing.T) {
	a := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa")
	if !CanSelectTenant([]Membership{{TenantID: a}}, a) {
		t.Fatal("expected membership")
	}
	if CanSelectTenant([]Membership{{TenantID: a}}, uuid.MustParse("0193e8a0-0000-7000-8000-0000000000bb")) {
		t.Fatal("expected rejection")
	}
}
