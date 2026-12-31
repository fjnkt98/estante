package main

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"os"

	"fmt"
	catalogv1 "github.com/fjnkt98/estante/api/gen/go/catalog/v1"
	"github.com/fjnkt98/estante/gateways/pkg/gateway"
	"github.com/fjnkt98/estante/observability"
	"github.com/labstack/echo/v5"
	"github.com/urfave/cli/v3"
	"google.golang.org/grpc/status"
)

type createItemRequest struct {
	ItemCode string `json:"item_code"`
	Title    string `json:"title"`
	Yen      int64  `json:"yen"`
}

type itemResponse struct {
	ItemCode string `json:"item_code"`
	Title    string `json:"title"`
	Yen      int64  `json:"yen"`
	ID       string `json:"id"`
}

func main() {
	cmd := &cli.Command{
		Name:   "gateway-acme",
		Usage:  "run the Acme HTTP gateway",
		Flags:  append(gateway.Flags(":8081"), observability.Flags()...),
		Action: run,
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		slog.New(slog.NewJSONHandler(os.Stdout, nil)).Error("gateway", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cmd *cli.Command) error {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	shutdown, err := observability.Setup(ctx, "estante-gateway-acme", observability.Load(cmd))
	if err != nil {
		return err
	}
	defer func() { _ = shutdown(context.Background()) }()
	cfg := gateway.LoadConfig(cmd)
	if cfg.GatewayToken == "" {
		return fmt.Errorf("ESTANTE_GATEWAY_TOKEN is required")
	}
	conn, err := gateway.Dial(cfg.BackendAddr)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	client := catalogv1.NewCatalogServiceClient(conn)

	e := gateway.NewEcho(gateway.Options{AllowOrigins: cfg.AllowOrigins, Logger: log})
	e.GET("/healthz", func(c *echo.Context) error { return c.String(http.StatusOK, "ok") })
	e.POST("/items", func(c *echo.Context) error {
		var body createItemRequest
		if err := json.UnmarshalDecode(jsontext.NewDecoder(c.Request().Body), &body); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid json"})
		}
		ctx := gateway.ForwardCredentials(c.Request().Context(), c.Request(), cfg.GatewayToken)
		product, err := client.CreateProduct(ctx, &catalogv1.CreateProductRequest{
			Sku:        body.ItemCode,
			Name:       body.Title,
			PriceCents: body.Yen,
			Currency:   "JPY",
		})
		if err != nil {
			return writeGRPCError(c, err)
		}
		return c.JSON(http.StatusOK, itemResponse{ID: product.GetId(), ItemCode: product.GetSku(), Title: product.GetName(), Yen: product.GetPriceCents()})
	})
	e.GET("/items/:id", func(c *echo.Context) error {
		ctx := gateway.ForwardCredentials(c.Request().Context(), c.Request(), cfg.GatewayToken)
		product, err := client.GetProduct(ctx, &catalogv1.GetProductRequest{Id: c.Param("id")})
		if err != nil {
			return writeGRPCError(c, err)
		}
		return c.JSON(http.StatusOK, itemResponse{ID: product.GetId(), ItemCode: product.GetSku(), Title: product.GetName(), Yen: product.GetPriceCents()})
	})
	log.Info("acme gateway listening", "addr", cfg.HTTPAddr)
	return gateway.Start(e, cfg.HTTPAddr, "estante-gateway-acme")
}

func writeGRPCError(c *echo.Context, err error) error {
	st := status.Convert(err)
	code := http.StatusInternalServerError
	switch st.Code() {
	case 3:
		code = http.StatusBadRequest
	case 5:
		code = http.StatusNotFound
	case 7:
		code = http.StatusForbidden
	case 16:
		code = http.StatusUnauthorized
	}
	return c.JSON(code, map[string]any{"code": int(st.Code()), "message": st.Message()})
}
