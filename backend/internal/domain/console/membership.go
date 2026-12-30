package console

import "github.com/google/uuid"

type Membership struct {
	TenantID   uuid.UUID
	TenantSlug string
	TenantName string
	Role       string
}

func CanSelectTenant(memberships []Membership, tenantID uuid.UUID) bool {
	for _, m := range memberships {
		if m.TenantID == tenantID {
			return true
		}
	}
	return false
}

func DefaultTenant(memberships []Membership) (uuid.UUID, bool) {
	if len(memberships) != 1 {
		return uuid.Nil, false
	}
	return memberships[0].TenantID, true
}
