package tenancy

import (
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type Membership struct {
	TenantID   uuid.UUID
	TenantSlug string
	TenantName string
	Role       string
	Projects   []Project
}

func CanSelectTenant(memberships []Membership, tenantID uuid.UUID) bool {
	return lo.ContainsBy(memberships, func(m Membership) bool {
		return m.TenantID == tenantID
	})
}

func DefaultTenant(memberships []Membership) (uuid.UUID, bool) {
	if len(memberships) != 1 {
		return uuid.Nil, false
	}
	return memberships[0].TenantID, true
}
