package gateway

import (
	"github.com/fjnkt98/estante/observability"
	"github.com/urfave/cli/v3"
)

type Config struct {
	HTTPAddr     string
	BackendAddr  string
	AllowOrigins []string
	TenantID     string
	GatewayToken string
}

func Flags(defaultHTTPAddr string) []cli.Flag {
	return []cli.Flag{
		observability.StringFlag("http-addr", "ESTANTE_HTTP_ADDR", defaultHTTPAddr, "HTTP listen address"),
		observability.StringFlag("backend-addr", "ESTANTE_BACKEND_ADDR", "localhost:9090", "backend gRPC address"),
		observability.StringFlag("cors-origins", "ESTANTE_CORS_ORIGINS", "http://localhost:5173,http://localhost:5174", "CORS origins"),
		observability.StringFlag("tenant-id", "ESTANTE_TENANT_ID", "", "fixed tenant ID"),
		observability.StringFlag("gateway-token", "ESTANTE_GATEWAY_TOKEN", "", "gateway token"),
	}
}

func LoadConfig(cmd *cli.Command) Config {
	return Config{
		HTTPAddr:     cmd.String("http-addr"),
		BackendAddr:  cmd.String("backend-addr"),
		AllowOrigins: SplitCSV(cmd.String("cors-origins")),
		TenantID:     cmd.String("tenant-id"),
		GatewayToken: cmd.String("gateway-token"),
	}
}
