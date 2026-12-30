#!/usr/bin/env bash
set -euo pipefail
create="$(curl -sS -H 'Authorization: Bearer est_acme_local_secret_key' -H 'Content-Type: application/json' \
  -d '{"sku":"sku-e2e","name":"e2e","priceCents":"100","currency":"JPY"}' \
  http://localhost:8080/v1/products)"
id="$(python3 -c 'import json,sys; print(json.loads(sys.argv[1])["id"])' "$create")"
curl -sS -H 'Authorization: Bearer est_acme_local_secret_key' "http://localhost:8080/v1/products/${id}" >/dev/null
curl -sS -H 'Authorization: Bearer est_acme_local_secret_key' -H 'Content-Type: application/json' \
  -d '{"item_code":"sku-e2e-acme","title":"acme","yen":200}' \
  http://localhost:8081/items >/dev/null
code="$(curl -sS -o /dev/null -w '%{http_code}' -H 'Authorization: Bearer est_other_local_secret_key' -H 'Content-Type: application/json' \
  -d '{"item_code":"x","title":"nope","yen":1}' http://localhost:8081/items)"
test "$code" = "403"
echo "e2e ok ${id}"
