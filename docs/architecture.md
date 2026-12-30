# アーキテクチャ

estante の実行時構成と、バックエンド内部の層を説明します。

## 実行時

```mermaid
flowchart LR
  Browser[Console / Demo / Merchant site]
  StdGW[Standard gateway]
  TenantGW[Tenant gateway]
  API[Backend gRPC API]
  Worker[Worker]
  PG[(PostgreSQL)]
  OS[(OpenSearch)]
  SQS[SQS]
  S3[S3]
  Cognito[Cognito]

  Browser --> StdGW
  Browser --> TenantGW
  Browser --> Cognito
  StdGW --> API
  TenantGW --> API
  API --> PG
  Worker --> PG
  Worker --> SQS
  Worker --> OS
  API --> S3
```

バックエンドは gRPC だけを公開します。REST はゲートウェイが grpc-gateway または手書きの変換で提供します。ゲートウェイは DB にも検索エンジンにも触れません。

コアのバックエンドはテナントごとに変えません。足りない機能は汎用の RPC とパラメータで足します。

## モジュラーモノリス

プロセスは `api` と `worker` です。proto のサービスはドメインごとに分けます。初期スライスは `CatalogService`、`SearchService`、`ConsoleService` です。後から Review、Event、Recommendation を足し、必要ならプロセスを分割します。

コントロールプレーンはテナント、プラン、キー、利用量、請求を扱う別モジュールです。データプレーンはカタログと検索です。詳細は [control-plane.md](control-plane.md) と [metering.md](metering.md) です。

各モジュールは次の 4 層です。

| 層 | 役割 |
| --- | --- |
| domain | I/O のない純粋な規則。時刻、ID、乱数は呼び出し側が渡す |
| usecase | ドメインとリポジトリのポートを組み合わせる。単体テストでは偽物を渡す |
| presentation | gRPC やワーカーの入口。認証済みの入力を usecase に渡す |
| repository | PostgreSQL、SQS、OpenSearch などの実装 |

依存は内側だけを向きます。usecase は repository の実装を知りません。

## ディレクトリ

層の中のディレクトリはサブドメインで止めます。

```
backend/internal/domain/catalog/*.go
backend/internal/usecase/catalog/*.go
backend/internal/presentation/catalog/*.go
backend/internal/repository/catalog/*.go
```

これより深いサブディレクトリは作りません。同じパッケージの中はファイルで分けます。パッケージ内のファイル境界は、必要になった時点で [declscope](https://github.com/mpyw/declscope) を入れます。今は入れていません。

`platform` は時計、ID、DB 接続、認証インターセプタなど、層をまたぐ実行時の部品です。

## データの流れ

PostgreSQL が正です。すべての業務テーブルに `tenant_id` を持ち、商品と outbox は行レベルセキュリティで隔離します。ID は UUIDv7 です。

商品作成は同じトランザクションで outbox に書きます。ワーカーが outbox を SQS に出し、受け取ったイベントを OpenSearch に載せます。初期の検索 RPC は PostgreSQL を読みます。OpenSearch の本検索は後続です。

トレースはゲートウェイから backend へ W3C Trace Context でつなぎます。詳細は [observability.md](observability.md) です。
