package config

import (
	"fmt"
	"strings"

	"github.com/samber/lo"
	"github.com/urfave/cli/v3"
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

func APIFlags() []cli.Flag {
	return []cli.Flag{
		StringFlag("grpc-addr", "ESTANTE_GRPC_ADDR", ":9090", "gRPC listen address"),
		StringFlag("database-url", "DATABASE_URL", "", "PostgreSQL URL"),
		StringFlag("cognito-issuer", "COGNITO_ISSUER", "", "Cognito issuer"),
		StringFlag("cognito-jwks-url", "COGNITO_JWKS_URL", "", "Cognito JWKS URL"),
		StringFlag("cognito-audience", "COGNITO_AUDIENCE", "", "Cognito audience"),
		StringFlag("aws-region", "AWS_REGION", "us-east-1", "AWS region"),
		StringFlag("aws-endpoint", "AWS_ENDPOINT_URL", "", "AWS endpoint URL"),
	}
}

func WorkerFlags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:    "database-url",
			Usage:   "PostgreSQL URL",
			Sources: cli.EnvVars("WORKER_DATABASE_URL", "DATABASE_URL"),
		},
		StringFlag("aws-region", "AWS_REGION", "us-east-1", "AWS region"),
		StringFlag("aws-endpoint", "AWS_ENDPOINT_URL", "", "AWS endpoint URL"),
		StringFlag("catalog-queue-url", "CATALOG_QUEUE_URL", "", "catalog SQS queue URL"),
		StringFlag("opensearch-url", "OPENSEARCH_URL", "http://localhost:9200", "OpenSearch URL"),
	}
}

func AWSCredentialFlags() []cli.Flag {
	return []cli.Flag{
		StringFlag("aws-access-key-id", "AWS_ACCESS_KEY_ID", "", "AWS access key ID"),
		StringFlag("aws-secret-access-key", "AWS_SECRET_ACCESS_KEY", "", "AWS secret access key"),
	}
}

func StringFlag(name, env, value, usage string) *cli.StringFlag {
	return &cli.StringFlag{
		Name:    name,
		Value:   value,
		Usage:   usage,
		Sources: cli.EnvVars(env),
	}
}

func LoadAPI(cmd *cli.Command) (API, error) {
	cfg := API{
		GRPCAddr:        cmd.String("grpc-addr"),
		DatabaseURL:     cmd.String("database-url"),
		CognitoIssuer:   cmd.String("cognito-issuer"),
		CognitoJWKSURL:  cmd.String("cognito-jwks-url"),
		CognitoAudience: cmd.String("cognito-audience"),
		AWSRegion:       cmd.String("aws-region"),
		AWSEndpoint:     cmd.String("aws-endpoint"),
	}
	if cfg.DatabaseURL == "" {
		return API{}, fmt.Errorf("DATABASE_URL is required")
	}
	return cfg, nil
}

func LoadWorker(cmd *cli.Command) (Worker, error) {
	cfg := Worker{
		DatabaseURL: cmd.String("database-url"),
		AWSRegion:   cmd.String("aws-region"),
		AWSEndpoint: cmd.String("aws-endpoint"),
		QueueURL:    cmd.String("catalog-queue-url"),
		OpenSearch:  cmd.String("opensearch-url"),
	}
	if cfg.DatabaseURL == "" {
		return Worker{}, fmt.Errorf("WORKER_DATABASE_URL is required")
	}
	if cfg.QueueURL == "" {
		return Worker{}, fmt.Errorf("CATALOG_QUEUE_URL is required")
	}
	return cfg, nil
}

func SplitCSV(v string) []string {
	return lo.FilterMap(strings.Split(v, ","), func(p string, _ int) (string, bool) {
		p = strings.TrimSpace(p)
		return p, p != ""
	})
}
