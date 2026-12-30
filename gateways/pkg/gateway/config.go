package gateway

import "os"

type Config struct {
	HTTPAddr     string
	BackendAddr  string
	AllowOrigins []string
	TenantID     string
	GatewayToken string
}

func LoadConfig(defaultHTTPAddr string) Config {
	httpAddr := os.Getenv("ESTANTE_HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = defaultHTTPAddr
	}
	backend := os.Getenv("ESTANTE_BACKEND_ADDR")
	if backend == "" {
		backend = "localhost:9090"
	}
	origins := os.Getenv("ESTANTE_CORS_ORIGINS")
	if origins == "" {
		origins = "http://localhost:5173,http://localhost:5174"
	}
	return Config{
		HTTPAddr:     httpAddr,
		BackendAddr:  backend,
		AllowOrigins: SplitCSV(origins),
		TenantID:     os.Getenv("ESTANTE_TENANT_ID"),
		GatewayToken: os.Getenv("ESTANTE_GATEWAY_TOKEN"),
	}
}
