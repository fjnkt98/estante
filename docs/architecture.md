# アーキテクチャ

estante の実行時構成と、バックエンド内部の層を説明します。ドメインの境界は [domain.md](domain.md) です。コードは初期スキャフォールドのままです。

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

コアのバックエンドはテナントごとに変えません。足りない機能は汎用の RPC とパラメータで足します。オプション定義を持たない加盟店向けの変換は、テナントゲートウェイが担います。

## モジュラーモノリス

プロセスは `api` と `worker` です。proto のサービスはドメインごとに分けます。

合意したコンテキストは次のとおりです。コアは search と recommendation です。支援は catalog、review、behavior です。汎用は tenancy と billing です。catalog、review、behavior は上流です。search は catalog の商品イベントと review の RatingSummary を読み取りモデルに載せます。recommendation は catalog と behavior のイベントを消費し、自分用の読み取りモデルを持ちます。コンテキスト同士は ID とイベントだけでつなぎます。内部の参照は UUID です。加盟店向け API と行動イベントの受け口は `external_id` です。

コントロールプレーンは tenancy と billing です。データプレーンは catalog、search、review、behavior、recommendation です。詳細は [control-plane.md](control-plane.md)、[metering.md](metering.md)、[domain.md](domain.md) です。

初期スライスの proto は `CatalogService`、`SearchService`、`ConsoleService` です。`ConsoleService` は tenancy に対応します。Review、behavior、recommendation のサービスはまだありません。必要ならプロセスを分割します。

各モジュールは次の 4 層です。

| 層 | 役割 |
| --- | --- |
| domain | I/O のない純粋な規則。時刻、ID、乱数は呼び出し側が渡す |
| usecase | ドメインとリポジトリのポートを組み合わせる。単体テストでは偽物を渡す |
| presentation | gRPC やワーカーの入口。認証済みの入力を usecase に渡す |
| repository | PostgreSQL、SQS、OpenSearch などの実装。outbox による配信もここ |

依存は内側だけを向きます。usecase は repository の実装を知りません。outbox はドメインモデルに含めません。配信の基盤です。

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

現行コードのパッケージ名は合意とずれます。`console` は tenancy、`usage` は billing に対応します。`outbox` は domain と usecase にもありますが、移す先は repository 側です。

## データの流れ

PostgreSQL が正です。合意したモデルでは、データプレーンの単位は Project です。初期スキャフォールドはすべての業務テーブルに `tenant_id` を持ち、商品と outbox は行レベルセキュリティで隔離します。ID は UUIDv7 です。加盟店向けの catalog API は、合意後は加盟店の `external_id` を使います。コンテキスト同士の参照は内部 UUID です。現行の取得 RPC は内部 UUID です。

商品の書き込みは、合意後は商品全体の upsert とそのバッチ形です。古い加盟店タイムスタンプの要求は `ABORTED` で拒否します。削除は墓標として残します。変更は同じトランザクションで outbox に書き、ワーカーが SQS に出し、search などの読み取りモデルへ届けます。search は版が新しいイベントだけを適用します。削除では文書を消さず、墓標を残します。初期スライスの検索 RPC は PostgreSQL を読みます。OpenSearch の本検索は後続です。

search のドメインは SearchPlan までを組み立てます。OpenSearch への翻訳は repository が行います。

トレースはゲートウェイから backend へ W3C Trace Context でつなぎます。詳細は [observability.md](observability.md) です。
