#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root/infra/local"
pool="$(terraform output -raw cognito_user_pool_id)"
client="$(terraform output -raw cognito_client_id)"
issuer="$(terraform output -raw cognito_issuer)"
jwks="$(terraform output -raw cognito_jwks_url)"
queue="$(terraform output -raw catalog_queue_url)"
cat > "$root/.env" <<EOF
DATABASE_URL=postgres://estante:estante@localhost:5432/estante?sslmode=disable
WORKER_DATABASE_URL=postgres://estante_worker:estante@localhost:5432/estante?sslmode=disable
AWS_REGION=us-east-1
AWS_ENDPOINT_URL=http://localhost:4566
AWS_ACCESS_KEY_ID=test
AWS_SECRET_ACCESS_KEY=test
OPENSEARCH_URL=http://localhost:9200
CATALOG_QUEUE_URL=${queue}
COGNITO_ISSUER=${issuer}
COGNITO_JWKS_URL=${jwks}
COGNITO_AUDIENCE=${client}
COGNITO_USER_POOL_ID=${pool}
EOF
cat > "$root/apps/console/.env" <<EOF
VITE_API_BASE=http://localhost:8080
VITE_COGNITO_AUTHORITY=${issuer}
VITE_COGNITO_CLIENT_ID=${client}
VITE_COGNITO_REDIRECT_URI=http://localhost:5173/callback
EOF
echo "wrote .env and apps/console/.env"
