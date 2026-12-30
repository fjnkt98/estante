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
	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:   "gateway-standard",
		Usage:  "run the standard HTTP gateway",
		Flags:  append(gateway.Flags(":8080"), observability.Flags()...),
		Action: run,
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		slog.New(slog.NewJSONHandler(os.Stdout, nil)).Error("gateway", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cmd *cli.Command) error {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	shutdown, err := observability.Setup(ctx, "estante-gateway-standard", observability.Load(cmd))
	if err != nil {
		return err
	}
	defer func() { _ = shutdown(context.Background()) }()
	cfg := gateway.LoadConfig(cmd)
	conn, err := gateway.Dial(cfg.BackendAddr)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	mux := runtime.NewServeMux(runtime.WithMetadata(gateway.Annotator))
	if err := catalogv1.RegisterCatalogServiceHandler(ctx, mux, conn); err != nil {
		return err
	}
	if err := searchv1.RegisterSearchServiceHandler(ctx, mux, conn); err != nil {
		return err
	}
	if err := consolev1.RegisterConsoleServiceHandler(ctx, mux, conn); err != nil {
		return err
	}

	e := gateway.NewEcho(gateway.Options{AllowOrigins: cfg.AllowOrigins, Logger: log})
	e.GET("/healthz", func(c *echo.Context) error {
		return c.String(200, "ok")
	})
	e.Any("/*", echo.WrapHandler(mux))
	log.Info("standard gateway listening", "addr", cfg.HTTPAddr)
	return gateway.Start(e, cfg.HTTPAddr, "estante-gateway-standard")
}
