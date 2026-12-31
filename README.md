# estante

estante は EC 向けのマルチテナント SaaS です。店舗が商品データを投入すると、検索、レコメンド、レビューを提供します。位置づけは Google Retail Search に近いです。趣味プロジェクトで、本番の AWS を想定しつつ、手元では AWS エミュレータに対して開発します。

合意したドメインモデルは [docs/domain.md](docs/domain.md) です。コード、proto、マイグレーションは初期スキャフォールドのままです。

## できること（初期スライス）

- 標準ゲートウェイ経由で商品を作成し、取得する
- Acme 向けカスタムゲートウェイ経由で、別の JSON 形のまま同じ RPC を呼ぶ
- API キー、公開キー、Cognito JWT で認証する
- カスタムゲートウェイに他テナントの資格情報を渡すと拒否する
- コンソールで Cognito ログインし、商品を作成する
- デモページのウィジェットが公開キーで商品を検索する
- 商品作成が outbox 経由でワーカーに届き、OpenSearch に載る

初期スライスの商品は SKU、名前、価格を 1 行に持ちます。合意した catalog は Product と Variant です。検索の本実装、レビュー、レコメンドは後続です。

## クイックスタート

前提は Docker と mise です。Go と Node は mise が入れます。

```bash
mise install
pnpm install
mise run up
mise run //backend:migrate
mise run //infra/local:init
mise run //infra/local:apply
mise run //backend:local-env
mise run //backend:seed
```

別ターミナルでプロセスを起動します。各タスクはルートの `mise.toml` と `mise.local.toml` の環境変数を受け取ります。

```bash
mise run //backend:api
mise run //backend:worker
mise run //gateways:standard
mise run //gateways:acme
mise run //apps/console:dev
mise run //apps/demo:dev
```

標準ゲートウェイは `http://localhost:8080`、Acme ゲートウェイは `http://localhost:8081` です。コンソールは `http://localhost:5173`、デモは `http://localhost:5174` です。コンソールの初期ユーザーは `owner@example.com` です。手元のログインはメールの一時コードです。コードは Floci の `/_aws/ses` で読めます。

商品作成の例です。この JSON は初期スライスの形です。

```bash
curl -sS -H 'Authorization: Bearer est_acme_local_secret_key' \
  -H 'Content-Type: application/json' \
  -d '{"sku":"sku-1","name":"棚","priceCents":"1200","currency":"JPY"}' \
  http://localhost:8080/v1/products
```

手元の確認は `mise run e2e` です。トレースを見る場合は `docker compose --profile otel up -d` のあと、各プロセスに `OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318` を渡します。Jaeger UI は `http://localhost:16686` です。

詳細は [docs/](docs/) を読んでください。ドメインは [docs/domain.md](docs/domain.md)、実行時構成は [docs/architecture.md](docs/architecture.md)、環境変数とタスクの約束は [docs/conventions.md](docs/conventions.md) です。
