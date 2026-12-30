package main

import (
	"context"
	"log/slog"
	"os"

	catalogv1 "github.com/fjnkt98/estante/api/gen/go/estante/catalog/v1"
	consolev1 "github.com/fjnkt98/estante/api/gen/go/estante/console/v1"
	searchv1 "github.com/fjnkt98/estante/api/gen/go/estante/search/v1"
	"github.com/fjnkt98/estante/gateways/pkg/gateway"
	"github.com/fjnkt98/estante/observability"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/labstack/echo/v5"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	shutdown, err := observability.Setup(context.Background(), "estante-gateway-standard")
	if err != nil {
		log.Error("telemetry", "err", err)
		os.Exit(1)
	}
	defer func() { _ = shutdown(context.Background()) }()
	cfg := gateway.LoadConfig(":8080")
	conn, err := gateway.Dial(cfg.BackendAddr)
	if err != nil {
		log.Error("dial", "err", err)
		os.Exit(1)
	}
	defer func() { _ = conn.Close() }()

	mux := runtime.NewServeMux(runtime.WithMetadata(gateway.Annotator))
	ctx := context.Background()
	if err := catalogv1.RegisterCatalogServiceHandler(ctx, mux, conn); err != nil {
		log.Error("register catalog", "err", err)
		os.Exit(1)
	}
	if err := searchv1.RegisterSearchServiceHandler(ctx, mux, conn); err != nil {
		log.Error("register search", "err", err)
		os.Exit(1)
	}
	if err := consolev1.RegisterConsoleServiceHandler(ctx, mux, conn); err != nil {
		log.Error("register console", "err", err)
		os.Exit(1)
	}

	e := gateway.NewEcho(gateway.Options{AllowOrigins: cfg.AllowOrigins, Logger: log})
	e.GET("/healthz", func(c *echo.Context) error {
		return c.String(200, "ok")
	})
	e.Any("/*", echo.WrapHandler(mux))
	log.Info("standard gateway listening", "addr", cfg.HTTPAddr)
	if err := gateway.Start(e, cfg.HTTPAddr, "estante-gateway-standard"); err != nil {
		log.Error("start", "err", err)
		os.Exit(1)
	}
}
