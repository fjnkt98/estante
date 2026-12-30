#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
mkdir -p bin
go build -o bin/api ./backend/cmd/api
go build -o bin/worker ./backend/cmd/worker
go build -o bin/seed ./backend/cmd/seed
go build -o bin/gateway-standard ./gateways/standard
go build -o bin/gateway-acme ./gateways/tenants/acme
pnpm build
