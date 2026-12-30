# catalog

catalog は Project ごとの商品カタログです。search、review、recommendation の上流です。位置づけは Shopify の商品構造と、Google Retail Search（AI Commerce Search）の検索向けフィールドです。

## Catalog

Catalog は Project ごとに 1 つです。Catalog 集約は AttributeDefinition を持ちます。

AttributeDefinition の型は string または number です。型の変更は禁止です。削除は定義を隠します。値を Product と Variant のどちらに載せるかは未決です。

## Product

Product は Shopify と同じく、Options と Variants を含む集約です。

| 項目 | 内容 |
| --- | --- |
| title | 商品名 |
| description | 説明 |
| brand | ブランド |
| category paths | `"A > B > C"` 形式のパス |
| tags | タグ |
| images | 画像 |
| status | `draft`、`active`、`archived`。検索対象は `active` だけ |
| 価格帯 | Variant から導出する |
| 在庫の有無 | Variant から導出する |

価格と在庫は Product には置きません。Variant だけが持ちます。

Product は内部の UUIDv7 と、商人の `external_id` を持ちます。`external_id` はカタログ内で一意です。API とイベントは `external_id` を使います。

## Variant

| 項目 | 内容 |
| --- | --- |
| SKU | 任意。一意ではない |
| selected options | 選択したオプション値 |
| price | 販売価格 |
| original price | 元価格 |
| availability | `in stock`、`out of stock`、`preorder`、`backorder` |
| image | 画像 |
| `external_id` | カタログ内で一意。API とイベントが使う |
| 内部 ID | UUIDv7 |

## 不変条件

- Product は Variant を 1 つ以上持つ
- 各 Variant は、各 Option について値をちょうど 1 つ持つ
- Variant のオプション組み合わせは Product 内で一意である
- original price は price 以上である
- 通貨は Project の通貨と一致する

## 書き込み

書き込みは商品全体の upsert です。Shopify の `productSet` に相当します。バッチ upsert もあります。

Variant の price と stock は部分更新できます。保存済みの商人タイムスタンプより古い更新は捨てます。

オプション定義を持たない商人は、テナントゲートウェイでこのモデルに合わせます。

## イベント

| イベント | 内容 |
| --- | --- |
| ProductUpserted | 商品の作成または更新。product version を持つ |
| ProductDeleted | 商品の削除。product version を持つ |

## 後回し

一括投入（ImportJob）は後回しです。

## 現行スキャフォールド

現行の Product は SKU、name、description、price_cents、currency を商品行に持ちます。Variant、Option、status、`external_id` はありません。SKU はテナント内で一意です。作成 RPC は `CreateProduct` です。イベント名は `product.created` です。
