package auth

import (
	"context"
	"fmt"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

type JWTVerifier struct {
	issuer   string
	audience string
	kf       keyfunc.Keyfunc
}

func NewJWTVerifier(ctx context.Context, jwksURL, issuer, audience string) (*JWTVerifier, error) {
	if jwksURL == "" || issuer == "" {
		return nil, fmt.Errorf("COGNITO_JWKS_URL and COGNITO_ISSUER are required")
	}
	kf, err := keyfunc.NewDefaultCtx(ctx, []string{jwksURL})
	if err != nil {
		return nil, fmt.Errorf("load jwks: %w", err)
	}
	return &JWTVerifier{issuer: issuer, audience: audience, kf: kf}, nil
}

func (v *JWTVerifier) Verify(token string) (string, error) {
	parsed, err := jwt.Parse(token, v.kf.Keyfunc, jwt.WithIssuer(v.issuer), jwt.WithValidMethods([]string{"RS256"}))
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnauthenticated, err)
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok || !parsed.Valid {
		return "", ErrUnauthenticated
	}
	if v.audience != "" {
		if !audienceMatches(claims, v.audience) {
			return "", fmt.Errorf("%w: audience mismatch", ErrUnauthenticated)
		}
	}
	sub, _ := claims["sub"].(string)
	if sub == "" {
		return "", fmt.Errorf("%w: missing sub", ErrUnauthenticated)
	}
	return sub, nil
}

func audienceMatches(claims jwt.MapClaims, audience string) bool {
	switch aud := claims["aud"].(type) {
	case string:
		return aud == audience
	case []any:
		for _, item := range aud {
			if s, ok := item.(string); ok && s == audience {
				return true
			}
		}
	}
	if clientID, _ := claims["client_id"].(string); clientID == audience {
		return true
	}
	return false
}
