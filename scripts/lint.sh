#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
bash scripts/check-backend-layout.sh
pinact run --fix=false --no-api
buf lint api
golangci-lint run ./...
pnpm lint
if [[ -d infra/local/.terraform ]]; then
  terraform -chdir=infra/local fmt -check
fi
