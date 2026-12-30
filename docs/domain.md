# ドメインモデル

estante の境界づけられたコンテキストと、コンテキスト同士のつなぎ方です。合意したモデルを書きます。コード、proto、マイグレーションは初期スキャフォールドのままです。DB スキーマはこの文書の対象外です。

各コンテキストの集約、不変条件、イベントは次のページにあります。

- [catalog](domain/catalog.md)
- [search](domain/search.md)
- [review](domain/review.md)
- [behavior](domain/behavior.md)
- [recommendation](domain/recommendation.md)
- [tenancy](domain/tenancy.md)
- [billing](domain/billing.md)

## サブドメイン

| 種類 | コンテキスト | 役割 |
| --- | --- | --- |
| コア | search, recommendation | 検索とレコメンド |
| 支援 | catalog, review, behavior | 商品、レビュー、行動イベント。コアが読む事実を持つ |
| 汎用 | tenancy, billing | テナント、プロジェクト、キー、プラン、利用量、請求 |

catalog、review、behavior は上流です。search は catalog の商品イベントと、review が渡す RatingSummary を読み取りモデルに載せます。recommendation は catalog と behavior のイベントを消費し、自分用の読み取りモデルを持ちます。コンテキスト同士は ID とイベントだけでつなぎます。あるコンテキストが、別コンテキストの集約を直接読み書きすることはしません。

行動イベントを検索の順位付けに使うことは、将来の候補です。今の合意には含めていません。

tenancy と billing がコントロールプレーンです。catalog、search、review、behavior、recommendation がデータプレーンです。

## コンテキストマップ

```mermaid
flowchart LR
  subgraph control["コントロールプレーン"]
    tenancy["tenancy"]
    billing["billing"]
  end

  subgraph upstream["上流"]
    catalog["catalog"]
    review["review"]
    behavior["behavior"]
  end

  subgraph core["コア"]
    search["search"]
    recommendation["recommendation"]
  end

  tenancy -->|"ProjectCreated で Catalog を初期化"| catalog
  tenancy -->|"ProjectCreated で SearchConfig を初期化"| search
  tenancy -->|"ProjectCreated で ReviewPolicy を初期化"| review
  tenancy -->|"Tenant と Plan"| billing
  catalog -->|"ProductUpserted と ProductDeleted"| search
  catalog -->|"Product の内部 ID"| review
  review -->|"RatingSummary"| search
  catalog -->|"商品イベント"| recommendation
  behavior -->|"行動イベント"| recommendation
  search -->|"attribution_token"| behavior
  recommendation -->|"attribution_token"| behavior
  tenancy -->|"Project の ID"| billing
```

図の矢印は、合意した依存だけです。

## 識別子

内部 ID は UUIDv7 です。コンテキスト同士の参照は内部 UUID を使います。

catalog の Product と Variant は、内部 ID に加えてカタログ内で一意な加盟店の `external_id` を持ちます。加盟店向け API と、behavior が受け取る行動イベントは `external_id` を使います。

Project がデータプレーンの単位です。Catalog、SearchConfig、ReviewPolicy は Project ごとに 1 つです。SynonymGroup と Placement は Project に属します。Placement は 1 つの Project に複数置けます。ApiKey は 1 つの Project に閉じます。

## 現行パッケージとの対応

| 現行 | 合意した位置 |
| --- | --- |
| `console` | tenancy |
| `usage` | billing |
| `outbox` | ドメインではない。配信の基盤であり、repository 側へ移す |
| `catalog` | catalog。ただし現行の Product は SKU、名前、価格を商品行に持つ |
| `search` | search。現行は問い合わせ文字列とページサイズの正規化だけ |

初期スキャフォールドはテナント単位です。API キーも公開キーも `tenant_id` に紐づきます。商品はバリアントを持たず、価格と通貨を商品が持ちます。SKU はテナント内で一意です。この対応表は、実装を移すときの出発点です。

## 未決

スキーマを決める前に埋める点です。細かい項目は実装時に決めます。

- AttributeDefinition の値を Product と Variant のどちらに載せるか
- Product の `external_id` と Variant の `external_id` は、同じ一意空間か別か
- 加盟店タイムスタンプは Product 単位か、Variant 単位か
- status `archived` と削除、および `ProductDeleted` の関係
- バッチ upsert は全件成功か、件ごとの成否か
- 画像は URL か、アップロードしたオブジェクトか
- 価格の単位
- メンバーは Tenant の全 Project を操作できるか
- ゲートウェイトークンは tenancy のどこに置くか
