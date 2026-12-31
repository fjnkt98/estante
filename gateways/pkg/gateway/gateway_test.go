package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/metadata"
)

const (
	acmeTenant  = "0193e8a0-0000-7000-8000-0000000000aa"
	otherTenant = "0193e8a0-0000-7000-8000-0000000000bb"
)

func TestForwardCredentialsUsesProcessTenantID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("X-Estante-Tenant-Id", otherTenant)
	req.Header.Set("X-Estante-Gateway-Tenant-Id", otherTenant)

	ctx := ForwardCredentials(context.Background(), req, acmeTenant)
	md, ok := metadata.FromOutgoingContext(ctx)
	require.True(t, ok)
	assert.Equal(t, []string{acmeTenant}, md.Get("x-estante-gateway-tenant-id"))
	assert.Equal(t, []string{otherTenant}, md.Get("x-estante-tenant-id"))
	assert.Equal(t, []string{"Bearer secret"}, md.Get("authorization"))
}

func TestForwardCredentialsOmitsEmptyPin(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Estante-Gateway-Tenant-Id", acmeTenant)

	ctx := ForwardCredentials(context.Background(), req, "")
	md, ok := metadata.FromOutgoingContext(ctx)
	require.True(t, ok)
	assert.Empty(t, md.Get("x-estante-gateway-tenant-id"))
}

func TestAnnotatorDoesNotForwardPinHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("X-Estante-Tenant-Id", acmeTenant)
	req.Header.Set("X-Estante-Gateway-Tenant-Id", acmeTenant)

	md := Annotator(context.Background(), req)
	assert.Empty(t, md.Get("x-estante-gateway-tenant-id"))
	assert.Equal(t, []string{acmeTenant}, md.Get("x-estante-tenant-id"))
	assert.Equal(t, []string{"Bearer secret"}, md.Get("authorization"))
}

func TestCORSAllowHeadersOmitsPin(t *testing.T) {
	e := NewEcho(Options{AllowOrigins: []string{"http://localhost:5173"}})
	req := httptest.NewRequest(http.MethodOptions, "/", nil)
	req.Header.Set(echo.HeaderOrigin, "http://localhost:5173")
	req.Header.Set(echo.HeaderAccessControlRequestMethod, http.MethodGet)
	req.Header.Set(echo.HeaderAccessControlRequestHeaders, "X-Estante-Gateway-Tenant-Id")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	allow := strings.ToLower(rec.Header().Get(echo.HeaderAccessControlAllowHeaders))
	assert.NotContains(t, allow, "x-estante-gateway-tenant-id")
}
