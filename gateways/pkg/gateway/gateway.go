package gateway

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/fjnkt98/estante/observability"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type Options struct {
	BackendAddr  string
	AllowOrigins []string
	GatewayToken string
	Logger       *slog.Logger
}

func Dial(backendAddr string) (*grpc.ClientConn, error) {
	return grpc.NewClient(
		backendAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
}

func Start(e *echo.Echo, addr, service string) error {
	return http.ListenAndServe(addr, observability.WrapHTTP(service, e))
}

func NewEcho(opts Options) *echo.Echo {
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))
	}
	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: opts.AllowOrigins,
		AllowHeaders: []string{
			echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization,
			"X-API-Key", "X-Estante-Public-Key", "X-Estante-Tenant-Id",
		},
	}))
	return e
}

func ForwardCredentials(ctx context.Context, r *http.Request, gatewayToken string) context.Context {
	md := metadata.MD{}
	if v := r.Header.Get("Authorization"); v != "" {
		md.Set("authorization", v)
	}
	if v := r.Header.Get("X-API-Key"); v != "" {
		md.Set("x-api-key", v)
	}
	if v := r.Header.Get("X-Estante-Public-Key"); v != "" {
		md.Set("x-estante-public-key", v)
	}
	if v := r.Header.Get("X-Estante-Tenant-Id"); v != "" {
		md.Set("x-estante-tenant-id", v)
	}
	if gatewayToken != "" {
		md.Set("x-estante-gateway-token", gatewayToken)
	}
	return metadata.NewOutgoingContext(ctx, md)
}

func Annotator(_ context.Context, r *http.Request) metadata.MD {
	md := metadata.MD{}
	if v := r.Header.Get("Authorization"); v != "" {
		md.Set("authorization", v)
	}
	if v := r.Header.Get("X-API-Key"); v != "" {
		md.Set("x-api-key", v)
	}
	if v := r.Header.Get("X-Estante-Public-Key"); v != "" {
		md.Set("x-estante-public-key", v)
	}
	if v := r.Header.Get("X-Estante-Tenant-Id"); v != "" {
		md.Set("x-estante-tenant-id", v)
	}
	return md
}

func SplitCSV(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
