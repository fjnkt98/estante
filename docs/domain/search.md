# search

search はコアです。catalog、review、behavior のイベントを消費し、自分用の読み取りモデルを持ちます。catalog の Product 集約は直接更新しません。

## SearchConfig

SearchConfig は Project ごとに 1 つです。

| 項目 | 内容 |
| --- | --- |
| field weights | フィールドの重み |
| searchable attributes | 検索対象の属性 |
| filterable attributes | 絞り込み対象の属性 |
| facetable attributes | ファセット対象の属性 |
| default sort | 既定の並び |
| 在庫切れの扱い | 在庫切れ商品を結果にどう出すか |

## SynonymGroup

SynonymGroup は同義語の集まりです。方向は双方向または一方向です。

## SearchQuery と SearchPlan

SearchQuery は値オブジェクトです。text、filters、sort、paging を持ちます。使えるフィールドは SearchConfig が許したものに限ります。

SearchPlan は純粋関数が SearchQuery と SearchConfig から組み立てます。repository が SearchPlan を OpenSearch の問い合わせに翻訳します。ドメインは OpenSearch の問い合わせを持ちません。

SearchPlan は、後から MerchandisingRule を足せる形にしておきます。

## 結果

結果は Product 単位です。一致した Variant を添えます。複数の filter は、同じ 1 つの Variant の中で同時に満たす必要があります。ある Variant が色の条件を満たし、別の Variant がサイズの条件を満たす、という組み合わせは一致にしません。

検索とレコメンドは `attribution_token` を返します。behavior のイベントがその値を返します。詳細は [behavior](behavior.md) です。

RatingSummary は review が公開レビューから作り、search に渡します。詳細は [review](review.md) です。

## 後回し

MerchandisingRule（pin、boost、bury、exclude）は後回しです。

## 現行スキャフォールド

現行の SearchService は問い合わせ文字列とページサイズだけを受けます。結果は catalog の Product メッセージです。検索の読み取りは PostgreSQL です。OpenSearch への投入は worker が行います。SearchConfig、SynonymGroup、SearchPlan、Variant 単位の一致はありません。
