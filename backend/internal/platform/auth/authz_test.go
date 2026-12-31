package auth

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestAllow(t *testing.T) {
	tenantID := uuid.MustParse("0193e8a0-0000-7000-8000-0000000000aa")
	owner := Principal{Kind: KindUser, TenantID: tenantID, Subject: "owner", Role: "owner", Scopes: []string{"*"}}
	admin := Principal{Kind: KindUser, TenantID: tenantID, Subject: "admin", Role: "admin", Scopes: []string{"*"}}
	member := Principal{Kind: KindUser, TenantID: tenantID, Subject: "member", Role: "member", Scopes: []string{"*"}}
	emptyRole := Principal{Kind: KindUser, TenantID: tenantID, Subject: "empty", Scopes: []string{"*"}}
	unknownRole := Principal{Kind: KindUser, TenantID: tenantID, Subject: "unknown", Role: "viewer", Scopes: []string{"*"}}
	consoleNoTenant := Principal{Kind: KindUser, Subject: "no-tenant"}
	secretRead := Principal{Kind: KindAPIKey, TenantID: tenantID, Scopes: []string{"catalog:read"}}
	secretWrite := Principal{Kind: KindAPIKey, TenantID: tenantID, Scopes: []string{"catalog:write"}}
	secretStar := Principal{Kind: KindAPIKey, TenantID: tenantID, Scopes: []string{"*"}}
	secretNone := Principal{Kind: KindAPIKey, TenantID: tenantID}
	publicRead := Principal{Kind: KindPublicKey, TenantID: tenantID, Scopes: []string{"catalog:read"}}
	publicWrite := Principal{Kind: KindPublicKey, TenantID: tenantID, Scopes: []string{"catalog:write"}}
	publicStar := Principal{Kind: KindPublicKey, TenantID: tenantID, Scopes: []string{"*"}}
	unknownKind := Principal{Kind: Kind("robot"), TenantID: tenantID, Scopes: []string{"*"}}

	tests := []struct {
		name      string
		principal Principal
		action    Action
		allow     bool
	}{
		{name: "console user without tenant can get_me", principal: consoleNoTenant, action: ActionTenancyGetMe, allow: true},
		{name: "console user without tenant can create_tenant", principal: consoleNoTenant, action: ActionTenancyCreateTenant, allow: true},
		{name: "empty role can get_me", principal: emptyRole, action: ActionTenancyGetMe, allow: true},
		{name: "secret key cannot create_tenant", principal: secretWrite, action: ActionTenancyCreateTenant, allow: false},
		{name: "owner can members.manage", principal: owner, action: ActionMembersManage, allow: true},
		{name: "admin cannot members.manage", principal: admin, action: ActionMembersManage, allow: false},
		{name: "member cannot members.manage", principal: member, action: ActionMembersManage, allow: false},
		{name: "owner can billing.read", principal: owner, action: ActionBillingRead, allow: true},
		{name: "admin cannot billing.read", principal: admin, action: ActionBillingRead, allow: false},
		{name: "admin can keys.manage", principal: admin, action: ActionKeysManage, allow: true},
		{name: "member cannot keys.manage", principal: member, action: ActionKeysManage, allow: false},
		{name: "admin can project.create", principal: admin, action: ActionProjectCreate, allow: true},
		{name: "member cannot project.create", principal: member, action: ActionProjectCreate, allow: false},
		{name: "admin can config.write", principal: admin, action: ActionConfigWrite, allow: true},
		{name: "member cannot config.write", principal: member, action: ActionConfigWrite, allow: false},
		{name: "admin can review.moderate", principal: admin, action: ActionReviewModerate, allow: true},
		{name: "member cannot review.moderate", principal: member, action: ActionReviewModerate, allow: false},
		{name: "member can catalog.read", principal: member, action: ActionCatalogRead, allow: true},
		{name: "member can catalog.write", principal: member, action: ActionCatalogWrite, allow: true},
		{name: "member can search", principal: member, action: ActionSearch, allow: true},
		{name: "member can review.read", principal: member, action: ActionReviewRead, allow: true},
		{name: "console user with empty role cannot catalog.read", principal: emptyRole, action: ActionCatalogRead, allow: false},
		{name: "console user with unknown role cannot catalog.read", principal: unknownRole, action: ActionCatalogRead, allow: false},
		{name: "console member with empty scopes can catalog.write", principal: Principal{Kind: KindUser, TenantID: tenantID, Role: "member"}, action: ActionCatalogWrite, allow: true},
		{name: "owner cannot recommendation.read", principal: owner, action: ActionRecommendationRead, allow: false},
		{name: "secret key with read scope can catalog.read", principal: secretRead, action: ActionCatalogRead, allow: true},
		{name: "secret key with read scope can search", principal: secretRead, action: ActionSearch, allow: true},
		{name: "secret key with read scope can review.read", principal: secretRead, action: ActionReviewRead, allow: true},
		{name: "secret key with read scope can recommendation.read", principal: secretRead, action: ActionRecommendationRead, allow: true},
		{name: "secret key without write scope cannot catalog.write", principal: secretRead, action: ActionCatalogWrite, allow: false},
		{name: "secret key with write scope can catalog.write", principal: secretWrite, action: ActionCatalogWrite, allow: true},
		{name: "secret key with write scope can catalog.read", principal: secretWrite, action: ActionCatalogRead, allow: true},
		{name: "secret key with write scope can review.write", principal: secretWrite, action: ActionReviewWrite, allow: true},
		{name: "secret key with write scope can behavior.write", principal: secretWrite, action: ActionBehaviorWrite, allow: true},
		{name: "secret key with write scope can behavior.purchase", principal: secretWrite, action: ActionBehaviorPurchase, allow: true},
		{name: "secret key with star can catalog.write", principal: secretStar, action: ActionCatalogWrite, allow: true},
		{name: "secret key without scopes cannot catalog.read", principal: secretNone, action: ActionCatalogRead, allow: false},
		{name: "secret key cannot get_me", principal: secretWrite, action: ActionTenancyGetMe, allow: false},
		{name: "secret key cannot members.manage", principal: secretWrite, action: ActionMembersManage, allow: false},
		{name: "secret key cannot keys.manage", principal: secretWrite, action: ActionKeysManage, allow: false},
		{name: "public key with read scope can catalog.read", principal: publicRead, action: ActionCatalogRead, allow: true},
		{name: "public key with read scope can search", principal: publicRead, action: ActionSearch, allow: true},
		{name: "public key with read scope can review.read", principal: publicRead, action: ActionReviewRead, allow: true},
		{name: "public key with read scope can recommendation.read", principal: publicRead, action: ActionRecommendationRead, allow: true},
		{name: "public key with read scope can behavior.write", principal: publicRead, action: ActionBehaviorWrite, allow: true},
		{name: "public key cannot catalog.write even with catalog:write scope", principal: publicWrite, action: ActionCatalogWrite, allow: false},
		{name: "public key cannot review.write", principal: publicWrite, action: ActionReviewWrite, allow: false},
		{name: "public key cannot behavior.purchase", principal: publicStar, action: ActionBehaviorPurchase, allow: false},
		{name: "public key cannot get_me", principal: publicRead, action: ActionTenancyGetMe, allow: false},
		{name: "public key cannot keys.manage", principal: publicStar, action: ActionKeysManage, allow: false},
		{name: "unknown kind denied", principal: unknownKind, action: ActionCatalogRead, allow: false},
		{name: "unknown action denied", principal: owner, action: Action("unknown.action"), allow: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Allow(tt.principal, tt.action)
			if tt.allow {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, ErrPermissionDenied)
		})
	}
}
