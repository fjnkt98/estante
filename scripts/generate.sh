#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
export PATH="$(go env GOPATH)/bin:${PATH}"
(cd api && buf generate)
sqlc generate -f backend/sqlc.yaml
pnpm --filter @estante/client generate
