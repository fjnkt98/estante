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

Product は加盟店タイムスタンプを 1 つ持ちます。版も持ちます。`archived` は生きている商品の状態です。削除は行を消さず、墓標として残します。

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

書き込みは商品全体の upsert と、そのバッチ形だけです。Shopify の `productSet` に相当します。

同時更新は稀だと仮定します。保存済みの加盟店タイムスタンプより古い要求は、gRPC の `ABORTED` で拒否します。エラー詳細に保存済みタイムスタンプを入れます。同じタイムスタンプの要求は受け付けます。

削除しても商品の行は残します。墓標として、版と加盟店タイムスタンプを持ちます。遅れて届いた古い upsert も、この墓標で拒否します。同じ `external_id` で作り直すと、その行を復活させ、版を続けます。

オプション定義を持たない加盟店は、テナントゲートウェイでこのモデルに合わせます。

フィールドごとのタイムスタンプと 3-way merge は検討しました。複雑すぎるので捨てました。同時更新が稀なら、商品単位のタイムスタンプで足ります。

## イベント

| イベント | 内容 |
| --- | --- |
| ProductUpserted | 商品の作成または更新。product version を持つ |
| ProductDeleted | 商品の削除。product version を持つ |

コンテキスト間のイベントは内部 UUID で Product を指します。受け側は、持っている版より新しいイベントだけを適用します。

## 後回し

一括投入（ImportJob）は後回しです。Variant の価格と在庫の部分更新も後回しです。モデルと API の形は、あとから足せるように開けておきます。足すときは Variant ごとのタイムスタンプが必要です。

## 現行スキャフォールド

現行の Product は SKU、name、description、price_cents、currency を商品行に持ちます。Variant、Option、状態、`external_id` はありません。SKU はテナント内で一意です。作成 RPC は `CreateProduct` です。イベント名は `product.created` です。
