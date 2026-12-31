package auth

import "github.com/samber/lo"

type Action string

const (
	ActionTenancyGetMe        Action = "tenancy.get_me"
	ActionTenancyCreateTenant Action = "tenancy.create_tenant"
	ActionMembersManage       Action = "members.manage"
	ActionBillingRead         Action = "billing.read"
	ActionProjectCreate       Action = "project.create"
	ActionKeysManage          Action = "keys.manage"
	ActionConfigWrite         Action = "config.write"
	ActionReviewModerate      Action = "review.moderate"
	ActionCatalogRead         Action = "catalog.read"
	ActionCatalogWrite        Action = "catalog.write"
	ActionSearch              Action = "search"
	ActionReviewRead          Action = "review.read"
	ActionReviewWrite         Action = "review.write"
	ActionRecommendationRead  Action = "recommendation.read"
	ActionBehaviorWrite       Action = "behavior.write"
	ActionBehaviorPurchase    Action = "behavior.purchase"
)

type grant struct {
	consoleAny   bool
	consoleRoles []string
	secretScopes []string
	publicScopes []string
}

var (
	ownerRoles   = []string{"owner"}
	adminRoles   = []string{"owner", "admin"}
	catalogRoles = []string{"owner", "admin", "member"}
	readScopes   = []string{"catalog:read", "catalog:write", "*"}
	writeScopes  = []string{"catalog:write", "*"}
)

var grants = map[Action]grant{
	ActionTenancyGetMe:        {consoleAny: true},
	ActionTenancyCreateTenant: {consoleAny: true},
	ActionMembersManage:       {consoleRoles: ownerRoles},
	ActionBillingRead:         {consoleRoles: ownerRoles},
	ActionProjectCreate:       {consoleRoles: adminRoles},
	ActionKeysManage:          {consoleRoles: adminRoles},
	ActionConfigWrite:         {consoleRoles: adminRoles},
	ActionReviewModerate:      {consoleRoles: adminRoles},
	ActionCatalogRead:         {consoleRoles: catalogRoles, secretScopes: readScopes, publicScopes: readScopes},
	ActionCatalogWrite:        {consoleRoles: catalogRoles, secretScopes: writeScopes},
	ActionSearch:              {consoleRoles: catalogRoles, secretScopes: readScopes, publicScopes: readScopes},
	ActionReviewRead:          {consoleRoles: catalogRoles, secretScopes: readScopes, publicScopes: readScopes},
	ActionRecommendationRead:  {secretScopes: readScopes, publicScopes: readScopes},
	ActionReviewWrite:         {secretScopes: writeScopes},
	ActionBehaviorWrite:       {secretScopes: writeScopes, publicScopes: readScopes},
	ActionBehaviorPurchase:    {secretScopes: writeScopes},
}

func Allow(p Principal, action Action) error {
	g, ok := grants[action]
	if !ok {
		return ErrPermissionDenied
	}
	switch p.Kind {
	case KindUser:
		if g.consoleAny || lo.Contains(g.consoleRoles, p.Role) {
			return nil
		}
	case KindAPIKey:
		if hasAnyScope(p.Scopes, g.secretScopes) {
			return nil
		}
	case KindPublicKey:
		if hasAnyScope(p.Scopes, g.publicScopes) {
			return nil
		}
	}
	return ErrPermissionDenied
}

func hasAnyScope(have, allowed []string) bool {
	return lo.SomeBy(allowed, func(scope string) bool {
		return lo.Contains(have, scope)
	})
}
