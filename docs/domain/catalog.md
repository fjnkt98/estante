# catalog

catalog は Project ごとの商品カタログです。search、review、recommendation の上流です。商品の形は Shopify に合わせます。検索向けの項目は Google Retail Search（AI Commerce Search）を参考にします。

## Catalog

Catalog は Project ごとに 1 つです。Catalog 集約は AttributeDefinition を持ちます。

AttributeDefinition の型は string または number です。型の変更はできません。削除すると、その定義は隠れます。値を Product と Variant のどちらに載せるかは未決です。

## Product

Product は Options と Variants を含む集約です。

| 項目 | 内容 |
| --- | --- |
| タイトル | 商品名 |
| 説明 | 説明文 |
| ブランド | ブランド |
| カテゴリパス | `"A > B > C"` の形 |
| タグ | タグ |
| 画像 | 画像 |
| 状態 | `draft`、`active`、`archived`。検索に出すのは `active` だけ |
| 価格帯 | Variant から求める |
| 在庫の有無 | Variant から求める |

価格と在庫は Product には置きません。Variant だけが持ちます。

Product は内部の UUIDv7 と、加盟店の `external_id` を持ちます。`external_id` はカタログ内で一意です。加盟店向け API は `external_id` を使います。ほかのコンテキストが Product を指すときは内部 UUID を使います。

## Variant

| 項目 | 内容 |
| --- | --- |
| SKU | 任意。一意でなくてよい |
| 選択したオプション | オプションごとの値 |
| 価格 | 販売価格 |
| 元価格 | 値下げ前の価格 |
| 在庫状態 | `in stock`、`out of stock`、`preorder`、`backorder` |
| 画像 | 画像 |
| `external_id` | カタログ内で一意。加盟店向け API が使う |
| 内部 ID | UUIDv7 |

## 不変条件

- Product は Variant を 1 つ以上持つ
- 各 Variant は、各 Option について値をちょうど 1 つ持つ
- Variant のオプション組み合わせは Product 内で一意である
- 元価格は価格以上である
- 通貨は Project の通貨と一致する

## 書き込み

書き込みは商品全体の upsert です。Shopify の `productSet` に相当します。バッチ upsert もあります。

Variant の価格と在庫は部分更新できます。保存済みの加盟店タイムスタンプより古い更新は捨てます。

オプション定義を持たない加盟店は、テナントゲートウェイでこのモデルに合わせます。

## イベント

| イベント | 内容 |
| --- | --- |
| ProductUpserted | 商品の作成または更新。product version を持つ |
| ProductDeleted | 商品の削除。product version を持つ |

コンテキスト間のイベントは内部 UUID で Product を指します。

## 後回し

一括投入（ImportJob）は後回しです。

## 現行スキャフォールド

現行の Product は SKU、name、description、price_cents、currency を商品行に持ちます。Variant、Option、状態、`external_id` はありません。SKU はテナント内で一意です。作成 RPC は `CreateProduct` です。イベント名は `product.created` です。
