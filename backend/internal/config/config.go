package config

import (
	"fmt"
	"os"
	"strings"
)

type API struct {
	GRPCAddr        string
	DatabaseURL     string
	CognitoIssuer   string
	CognitoJWKSURL  string
	CognitoAudience string
	AWSRegion       string
	AWSEndpoint     string
}

type Worker struct {
	DatabaseURL string
	AWSRegion   string
	AWSEndpoint string
	QueueURL    string
	OpenSearch  string
}

type Gateway struct {
	HTTPAddr     string
	BackendAddr  string
	AllowOrigins []string
	TenantID     string
	GatewayToken string
}

func LoadAPI() (API, error) {
	cfg := API{
		GRPCAddr:        getenv("ESTANTE_GRPC_ADDR", ":9090"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		CognitoIssuer:   os.Getenv("COGNITO_ISSUER"),
		CognitoJWKSURL:  os.Getenv("COGNITO_JWKS_URL"),
		CognitoAudience: os.Getenv("COGNITO_AUDIENCE"),
		AWSRegion:       getenv("AWS_REGION", "us-east-1"),
		AWSEndpoint:     os.Getenv("AWS_ENDPOINT_URL"),
	}
	if cfg.DatabaseURL == "" {
		return API{}, fmt.Errorf("DATABASE_URL is required")
	}
	return cfg, nil
}

func LoadWorker() (Worker, error) {
	cfg := Worker{
		DatabaseURL: os.Getenv("WORKER_DATABASE_URL"),
		AWSRegion:   getenv("AWS_REGION", "us-east-1"),
		AWSEndpoint: os.Getenv("AWS_ENDPOINT_URL"),
		QueueURL:    os.Getenv("CATALOG_QUEUE_URL"),
		OpenSearch:  getenv("OPENSEARCH_URL", "http://localhost:9200"),
	}
	if cfg.DatabaseURL == "" {
		cfg.DatabaseURL = os.Getenv("DATABASE_URL")
	}
	if cfg.DatabaseURL == "" {
		return Worker{}, fmt.Errorf("WORKER_DATABASE_URL is required")
	}
	if cfg.QueueURL == "" {
		return Worker{}, fmt.Errorf("CATALOG_QUEUE_URL is required")
	}
	return cfg, nil
}

func LoadGateway() Gateway {
	origins := getenv("ESTANTE_CORS_ORIGINS", "http://localhost:5173,http://localhost:5174")
	return Gateway{
		HTTPAddr:     getenv("ESTANTE_HTTP_ADDR", ":8080"),
		BackendAddr:  getenv("ESTANTE_BACKEND_ADDR", "localhost:9090"),
		AllowOrigins: splitCSV(origins),
		TenantID:     os.Getenv("ESTANTE_TENANT_ID"),
		GatewayToken: os.Getenv("ESTANTE_GATEWAY_TOKEN"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitCSV(v string) []string {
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
