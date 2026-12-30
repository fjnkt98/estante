package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"

	catalogv1 "github.com/fjnkt98/estante/api/gen/go/estante/catalog/v1"
	"github.com/fjnkt98/estante/gateways/pkg/gateway"
	"github.com/fjnkt98/estante/observability"
	"github.com/labstack/echo/v5"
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
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	shutdown, err := observability.Setup(context.Background(), "estante-gateway-acme")
	if err != nil {
		log.Error("telemetry", "err", err)
		os.Exit(1)
	}
	defer func() { _ = shutdown(context.Background()) }()
	cfg := gateway.LoadConfig(":8081")
	if cfg.GatewayToken == "" {
		log.Error("ESTANTE_GATEWAY_TOKEN is required")
		os.Exit(1)
	}
	conn, err := gateway.Dial(cfg.BackendAddr)
	if err != nil {
		log.Error("dial", "err", err)
		os.Exit(1)
	}
	defer func() { _ = conn.Close() }()
	client := catalogv1.NewCatalogServiceClient(conn)

	e := gateway.NewEcho(gateway.Options{AllowOrigins: cfg.AllowOrigins, Logger: log})
	e.GET("/healthz", func(c *echo.Context) error { return c.String(http.StatusOK, "ok") })
	e.POST("/items", func(c *echo.Context) error {
		var body createItemRequest
		if err := json.NewDecoder(c.Request().Body).Decode(&body); err != nil {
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
	if err := gateway.Start(e, cfg.HTTPAddr, "estante-gateway-acme"); err != nil {
		log.Error("start", "err", err)
		os.Exit(1)
	}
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
