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

catalog、review、behavior は上流です。search と recommendation は上流のイベントを消費し、自分用の読み取りモデルを持ちます。コンテキスト同士は ID とイベントだけでつなぎます。あるコンテキストが、別コンテキストの集約を直接読み書きすることはしません。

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

  tenancy -->|"ProjectCreated で Catalog と SearchConfig などを初期化"| catalog
  tenancy -->|"ProjectCreated"| search
  tenancy -->|"Tenant と Plan"| billing
  catalog -->|"ProductUpserted と ProductDeleted"| search
  catalog -->|"Product の ID"| review
  review -->|"公開レビューから作った RatingSummary"| search
  catalog -->|"商品イベント"| recommendation
  review -->|"レビューイベント"| recommendation
  behavior -->|"行動イベント"| search
  behavior -->|"行動イベント"| recommendation
  search -->|"attribution_token"| behavior
  recommendation -->|"attribution_token"| behavior
  tenancy -->|"Project の ID"| billing
```

図の矢印は、合意した依存だけです。読み取りモデルに何を載せるかの細部は、各コンテキストのページと未決に分けます。

## 識別子

内部 ID は UUIDv7 です。catalog の Product と Variant は、内部 ID に加えてカタログ内で一意な商人の `external_id` を持ちます。API とイベントは `external_id` を使います。

Project がデータプレーンの単位です。Catalog、SearchConfig、ReviewPolicy は Project ごとに 1 つです。ApiKey は 1 つの Project に閉じます。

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

合意に含まれていない点です。実装やスキーマを決める前に埋める必要があります。

- AttributeDefinition の値を Product と Variant のどちらに載せるか
- Product の `external_id` と Variant の `external_id` は、同じ一意空間か別か
- 商人タイムスタンプは Product 単位か。価格と在庫の部分更新では Variant 単位か
- バッチ upsert は全件成功か、件ごとの成否か
- `ProductDeleted` と status `archived` の関係
- 画像は URL か、アップロードしたオブジェクトか
- カテゴリパスは 1 商品に複数持てるか
- 価格の単位
- SearchConfig の在庫切れの扱いが取りうる値
- SynonymGroup は Project に属するか
- SearchConfig の対象に、title など組み込みフィールドを含むか
- search が behavior のイベントから何を読み取りモデルにするか
- recommendation が catalog と review のどのイベントを読むか
- `attribution_token` の中身、必須かどうか、有効期限
- レビューの投稿主体
- レビュー編集で pending に戻す条件
- RatingSummary を search に渡すイベント名
- BehaviorEvent の型ごとの固有フィールド
- purchase に使う秘密鍵は ApiKey の secret と同じか
- Placement は Project あたり複数持てるか
- レコメンドスコアの入力
- fallback は similar、bought_together、popular と同じ集合か
- メンバーは Tenant の全 Project を操作できるか
- ゲートウェイトークンは tenancy に含めるか
- ProjectCreated が初期化する対象の完全な一覧
- ApiKey の scopes の一覧
- Subscription の status が取りうる値
- 期間の途中で Plan を変えられるか
- Invoice を誰がいつ draft から finalized にするか
- コンテキストをまたぐ ID は内部 UUID か `external_id` か。catalog の API とイベントは `external_id` を使う、とだけ決まっている
