# estante

estante は EC 向けのマルチテナント SaaS です。店舗が商品データを投入すると、検索、レコメンド、レビューを提供します。位置づけは Google Retail Search に近いです。趣味プロジェクトで、本番の AWS を想定しつつ、手元では AWS エミュレータに対して開発します。

## できること（初期スライス）

- 標準ゲートウェイ経由で商品を作成し、取得する
- Acme 向けカスタムゲートウェイ経由で、別の JSON 形のまま同じ RPC を呼ぶ
- API キー、公開キー、Cognito JWT で認証する
- カスタムゲートウェイに他テナントの資格情報を渡すと拒否する
- コンソールで Cognito ログインし、商品を作成する
- デモページのウィジェットが公開キーで商品を検索する
- 商品作成が outbox 経由でワーカーに届き、OpenSearch に載る

検索の本実装、レビュー、レコメンドは後続です。

## クイックスタート

前提は Docker、mise、Go、Node です。

```bash
mise install
docker compose up -d
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/estante?sslmode=disable'
dbmate --migrations-dir backend/db/migrations --no-dump-schema up
terraform -chdir=infra/local init
terraform -chdir=infra/local apply
bash scripts/write-local-env.sh
CONSOLE_USER_SUB="$(aws --endpoint-url http://localhost:4566 cognito-idp admin-get-user --user-pool-id "$(terraform -chdir=infra/local output -raw cognito_user_pool_id)" --username owner@example.com --query 'UserAttributes[?Name==`sub`].Value' --output text)"
# AWS CLI が無い場合は Floci の AdminGetUser で sub を取り、次を実行する
go run ./backend/cmd/seed
```

別ターミナルでプロセスを起動します。

```bash
set -a; source .env; set +a
go run ./backend/cmd/api
go run ./backend/cmd/worker
go run ./gateways/standard
ESTANTE_HTTP_ADDR=:8081 ESTANTE_GATEWAY_TOKEN=gw_acme_local_gateway_token go run ./gateways/tenants/acme
pnpm --filter @estante/console dev
pnpm --filter @estante/demo dev
```

標準ゲートウェイは `http://localhost:8080`、Acme ゲートウェイは `http://localhost:8081` です。コンソールは `http://localhost:5173`、デモは `http://localhost:5174` です。コンソールの初期ユーザーは `owner@example.com` / `EstanteLocal1!` です。

商品作成の例です。

```bash
curl -sS -H 'Authorization: Bearer est_acme_local_secret_key' \
  -H 'Content-Type: application/json' \
  -d '{"sku":"sku-1","name":"棚","priceCents":"1200","currency":"JPY"}' \
  http://localhost:8080/v1/products
```

トレースを見る場合は `docker compose --profile otel up -d` のあと、各プロセスに `OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318` を渡します。Jaeger UI は `http://localhost:16686` です。

詳細は [docs/](docs/) を読んでください。
