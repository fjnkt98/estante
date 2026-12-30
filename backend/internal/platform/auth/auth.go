package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/samber/lo"
)

type Kind string

const (
	KindAPIKey    Kind = "api_key"
	KindPublicKey Kind = "public_key"
	KindUser      Kind = "user"
)

type Principal struct {
	Kind     Kind
	TenantID uuid.UUID
	Subject  string
	Scopes   []string
	Role     string
}

type ctxKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}

func RequirePrincipal(ctx context.Context) (Principal, error) {
	p, ok := PrincipalFrom(ctx)
	if !ok {
		return Principal{}, ErrUnauthenticated
	}
	return p, nil
}

func HashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func BearerToken(header string) string {
	header = strings.TrimSpace(header)
	if header == "" {
		return ""
	}
	const prefix = "bearer "
	if len(header) >= len(prefix) && strings.EqualFold(header[:len(prefix)], prefix) {
		return strings.TrimSpace(header[len(prefix):])
	}
	return header
}

func LooksLikeJWT(token string) bool {
	return strings.Count(token, ".") == 2
}

var (
	ErrUnauthenticated  = errors.New("unauthenticated")
	ErrPermissionDenied = errors.New("permission denied")
)

func RequireScope(p Principal, scope string) error {
	if lo.Contains(p.Scopes, scope) || lo.Contains(p.Scopes, "*") {
		return nil
	}
	if p.Kind == KindUser {
		return nil
	}
	return fmt.Errorf("%w: missing scope %s", ErrPermissionDenied, scope)
}

func RequireWrite(p Principal) error {
	if p.Kind == KindPublicKey {
		return fmt.Errorf("%w: public keys are read-only", ErrPermissionDenied)
	}
	return RequireScope(p, "catalog:write")
}

func RequireRead(p Principal) error {
	if err := RequireScope(p, "catalog:read"); err == nil {
		return nil
	}
	return RequireScope(p, "catalog:write")
}
