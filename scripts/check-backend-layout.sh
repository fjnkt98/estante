#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
internal="$root/backend/internal"
fail=0

for layer in domain usecase presentation repository; do
  dir="$internal/$layer"
  if [[ ! -d "$dir" ]]; then
    echo "missing layer directory: backend/internal/$layer" >&2
    fail=1
    continue
  fi
  while IFS= read -r -d '' sub; do
    extra="$(find "$sub" -mindepth 1 -type d | head -n 1 || true)"
    if [[ -n "$extra" ]]; then
      echo "layer directory is deeper than subdomain: ${extra#$root/}" >&2
      fail=1
    fi
  done < <(find "$dir" -mindepth 1 -maxdepth 1 -type d -print0)
done

exit "$fail"
