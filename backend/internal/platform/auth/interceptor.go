package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/fjnkt98/estante/backend/internal/db"
	"github.com/fjnkt98/estante/backend/internal/platform/metering"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Directory interface {
	GetAPIKeyByHash(ctx context.Context, keyHash string) (db.ApiKey, error)
	GetPublicKeyByHash(ctx context.Context, keyHash string) (db.PublicKey, error)
	GetGatewayTokenByHash(ctx context.Context, tokenHash string) (db.GatewayToken, error)
	ListMembershipsBySub(ctx context.Context, userSub string) ([]db.ListMembershipsBySubRow, error)
	GetMembership(ctx context.Context, arg db.GetMembershipParams) (db.GetMembershipRow, error)
}

type Interceptor struct {
	dir Directory
	jwt *JWTVerifier
}

func NewInterceptor(dir Directory, jwt *JWTVerifier) *Interceptor {
	return &Interceptor{dir: dir, jwt: jwt}
}

func (i *Interceptor) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if isPublic(info.FullMethod) {
			return handler(ctx, req)
		}
		p, err := i.authenticate(ctx)
		if err != nil {
			return nil, err
		}
		if p.TenantID != uuid.Nil {
			trace.SpanFromContext(ctx).SetAttributes(attribute.String("estante.tenant_id", p.TenantID.String()))
			metering.SetTenant(ctx, p.TenantID)
		}
		return handler(WithPrincipal(ctx, p), req)
	}
}

func isPublic(method string) bool {
	return strings.HasSuffix(method, "/grpc.health.v1.Health/Check")
}

func (i *Interceptor) authenticate(ctx context.Context) (Principal, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	token := first(md, "authorization")
	if token == "" {
		token = first(md, "x-api-key")
	}
	publicKey := first(md, "x-estante-public-key")
	gatewayToken := first(md, "x-estante-gateway-token")
	requestedTenant := first(md, "x-estante-tenant-id")

	var (
		p   Principal
		err error
	)
	switch {
	case publicKey != "":
		p, err = i.publicKey(ctx, publicKey)
	case token != "":
		raw := BearerToken(token)
		if LooksLikeJWT(raw) {
			p, err = i.user(ctx, raw, requestedTenant)
		} else {
			p, err = i.apiKey(ctx, raw)
		}
	default:
		return Principal{}, status.Error(codes.Unauthenticated, "missing credentials")
	}
	if err != nil {
		return Principal{}, err
	}
	if err := i.enforceGatewayPin(ctx, gatewayToken, p); err != nil {
		return Principal{}, err
	}
	return p, nil
}

func (i *Interceptor) apiKey(ctx context.Context, secret string) (Principal, error) {
	row, err := i.dir.GetAPIKeyByHash(ctx, HashSecret(secret))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Principal{}, status.Error(codes.Unauthenticated, "invalid api key")
		}
		return Principal{}, status.Errorf(codes.Internal, "lookup api key: %v", err)
	}
	if row.RevokedAt.Valid {
		return Principal{}, status.Error(codes.Unauthenticated, "api key revoked")
	}
	return Principal{
		Kind:     KindAPIKey,
		TenantID: uuid.UUID(row.TenantID.Bytes),
		Subject:  row.ID.String(),
		Scopes:   row.Scopes,
	}, nil
}

func (i *Interceptor) publicKey(ctx context.Context, secret string) (Principal, error) {
	row, err := i.dir.GetPublicKeyByHash(ctx, HashSecret(secret))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Principal{}, status.Error(codes.Unauthenticated, "invalid public key")
		}
		return Principal{}, status.Errorf(codes.Internal, "lookup public key: %v", err)
	}
	if row.RevokedAt.Valid {
		return Principal{}, status.Error(codes.Unauthenticated, "public key revoked")
	}
	return Principal{
		Kind:     KindPublicKey,
		TenantID: uuid.UUID(row.TenantID.Bytes),
		Subject:  row.ID.String(),
		Scopes:   row.Scopes,
	}, nil
}

func (i *Interceptor) user(ctx context.Context, token, requestedTenant string) (Principal, error) {
	if i.jwt == nil {
		return Principal{}, status.Error(codes.Unauthenticated, "jwt verification is not configured")
	}
	sub, err := i.jwt.Verify(token)
	if err != nil {
		return Principal{}, status.Error(codes.Unauthenticated, "invalid token")
	}
	memberships, err := i.dir.ListMembershipsBySub(ctx, sub)
	if err != nil {
		return Principal{}, status.Errorf(codes.Internal, "lookup memberships: %v", err)
	}
	p := Principal{Kind: KindUser, Subject: sub, Scopes: []string{"*"}}
	if requestedTenant == "" {
		if len(memberships) == 1 {
			p.TenantID = uuid.UUID(memberships[0].TenantID.Bytes)
			p.Role = memberships[0].Role
		}
		return p, nil
	}
	tenantID, err := uuid.Parse(requestedTenant)
	if err != nil {
		return Principal{}, status.Error(codes.InvalidArgument, "invalid tenant id")
	}
	member, err := i.dir.GetMembership(ctx, db.GetMembershipParams{
		TenantID: pgUUID(tenantID),
		UserSub:  sub,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Principal{}, status.Error(codes.PermissionDenied, "not a member of tenant")
		}
		return Principal{}, status.Errorf(codes.Internal, "lookup membership: %v", err)
	}
	p.TenantID = tenantID
	p.Role = member.Role
	return p, nil
}

func (i *Interceptor) enforceGatewayPin(ctx context.Context, gatewayToken string, p Principal) error {
	if gatewayToken == "" {
		return nil
	}
	row, err := i.dir.GetGatewayTokenByHash(ctx, HashSecret(gatewayToken))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return status.Error(codes.Unauthenticated, "invalid gateway token")
		}
		return status.Errorf(codes.Internal, "lookup gateway token: %v", err)
	}
	if row.RevokedAt.Valid {
		return status.Error(codes.Unauthenticated, "gateway token revoked")
	}
	pinned := uuid.UUID(row.TenantID.Bytes)
	if p.TenantID == uuid.Nil {
		return status.Error(codes.PermissionDenied, "tenant is required for a pinned gateway")
	}
	if p.TenantID != pinned {
		return status.Error(codes.PermissionDenied, "credential tenant does not match gateway tenant")
	}
	return nil
}

func first(md metadata.MD, key string) string {
	vals := md.Get(key)
	if len(vals) == 0 {
		return ""
	}
	return vals[0]
}
