package main

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/fjnkt98/estante/backend/internal/config"
	"github.com/fjnkt98/estante/backend/internal/platform/awsx"
	"github.com/urfave/cli/v3"
)

type terraformOutput struct {
	Value string `json:"value"`
}

func main() {
	cmd := &cli.Command{
		Name:  "localenv",
		Usage: "write Terraform outputs into mise.local.toml",
		Flags: append([]cli.Flag{
			config.StringFlag("aws-region", "AWS_REGION", "us-east-1", "AWS region"),
			config.StringFlag("aws-endpoint", "AWS_ENDPOINT_URL", "", "AWS endpoint URL"),
		}, config.AWSCredentialFlags()...),
		Action: run,
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "localenv: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cmd *cli.Command) error {
	root, err := repoRoot()
	if err != nil {
		return err
	}
	outputs, err := terraformOutputs(root)
	if err != nil {
		return err
	}
	pool := outputs["cognito_user_pool_id"]
	client := outputs["cognito_client_id"]
	issuer := outputs["cognito_issuer"]
	jwks := outputs["cognito_jwks_url"]
	queue := outputs["catalog_queue_url"]
	username := outputs["console_username"]
	if pool == "" || client == "" || issuer == "" || jwks == "" || queue == "" || username == "" {
		return fmt.Errorf("terraform outputs are incomplete")
	}
	sub, err := consoleUserSub(ctx, cmd, pool, username)
	if err != nil {
		return err
	}
	values := map[string]string{
		"CATALOG_QUEUE_URL":      queue,
		"COGNITO_AUDIENCE":       client,
		"COGNITO_ISSUER":         issuer,
		"COGNITO_JWKS_URL":       jwks,
		"COGNITO_USER_POOL_ID":   pool,
		"CONSOLE_USER_SUB":       sub,
		"VITE_COGNITO_AUTHORITY": issuer,
		"VITE_COGNITO_CLIENT_ID": client,
	}
	path := filepath.Join(root, "mise.local.toml")
	merged, err := mergeLocalEnv(path, values)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(merged), 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %s\n", path)
	return nil
}

func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found")
		}
		dir = parent
	}
}

func terraformOutputs(root string) (map[string]string, error) {
	cmd := exec.Command("terraform", "-chdir="+filepath.Join(root, "infra/local"), "output", "-json")
	cmd.Stderr = os.Stderr
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("terraform output: %w", err)
	}
	var decoded map[string]terraformOutput
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil, err
	}
	out := make(map[string]string, len(decoded))
	for key, item := range decoded {
		out[key] = item.Value
	}
	return out, nil
}

func consoleUserSub(ctx context.Context, cmd *cli.Command, pool, username string) (string, error) {
	cfg, err := awsx.Load(ctx, awsx.Options{
		Region:          cmd.String("aws-region"),
		Endpoint:        cmd.String("aws-endpoint"),
		AccessKeyID:     cmd.String("aws-access-key-id"),
		SecretAccessKey: cmd.String("aws-secret-access-key"),
	})
	if err != nil {
		return "", err
	}
	client := cognitoidentityprovider.NewFromConfig(cfg)
	out, err := client.AdminGetUser(ctx, &cognitoidentityprovider.AdminGetUserInput{
		UserPoolId: aws.String(pool),
		Username:   aws.String(username),
	})
	if err != nil {
		return "", fmt.Errorf("admin get user: %w", err)
	}
	for _, attr := range out.UserAttributes {
		if aws.ToString(attr.Name) == "sub" {
			return aws.ToString(attr.Value), nil
		}
	}
	return "", fmt.Errorf("console user has no sub")
}

func mergeLocalEnv(path string, generated map[string]string) (string, error) {
	existing := map[string]string{}
	if raw, err := os.ReadFile(path); err == nil {
		existing = parseEnvTable(string(raw))
	} else if !os.IsNotExist(err) {
		return "", err
	}
	for key, value := range generated {
		existing[key] = value
	}
	keys := make([]string, 0, len(existing))
	for key := range existing {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("[env]\n")
	for _, key := range keys {
		fmt.Fprintf(&b, "%s = %q\n", key, existing[key])
	}
	return b.String(), nil
}

func parseEnvTable(raw string) map[string]string {
	out := map[string]string{}
	inEnv := false
	for _, line := range strings.Split(raw, "\n") {
		trim := strings.TrimSpace(line)
		if trim == "[env]" {
			inEnv = true
			continue
		}
		if strings.HasPrefix(trim, "[") {
			inEnv = false
			continue
		}
		if !inEnv || trim == "" || strings.HasPrefix(trim, "#") {
			continue
		}
		key, value, ok := strings.Cut(trim, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"`)
		out[key] = value
	}
	return out
}
