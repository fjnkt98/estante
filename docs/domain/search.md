# search

search はコアです。catalog の商品イベントと、review が渡す RatingSummary を読み取りモデルに載せます。catalog の Product 集約は直接更新しません。行動イベントを順位付けに使うことは、将来の候補です。

検索インデックスは非同期のイベントで更新します。持っている版より新しいイベントだけを適用します。削除では文書を消さず、墓標を残します。

## SearchConfig

SearchConfig は Project ごとに 1 つです。

| 項目 | 内容 |
| --- | --- |
| フィールドの重み | title など組み込みフィールドと、検索対象の属性 |
| 検索対象の属性 | 全文検索に使う属性 |
| 絞り込み対象の属性 | filter に使える属性 |
| ファセット対象の属性 | ファセットに出す属性 |
| 既定の並び | 指定が無いときのソート |
| 在庫切れの扱い | 在庫切れ商品を結果にどう出すか |

## SynonymGroup

SynonymGroup は Project に属する同義語の集まりです。方向は双方向または一方向です。

## SearchQuery と SearchPlan

SearchQuery は値オブジェクトです。検索語、filter、ソート、ページを持ちます。使えるフィールドは SearchConfig が許したものに限ります。

SearchPlan は純粋関数が SearchQuery と SearchConfig から組み立てます。repository が SearchPlan を OpenSearch の問い合わせに翻訳します。ドメインは OpenSearch の問い合わせ文を持ちません。

SearchPlan は、後から MerchandisingRule を足せる形にしておきます。

## 結果

結果は Product 単位です。一致した Variant を添えます。複数の filter は、同じ 1 つの Variant の中で同時に満たす必要があります。ある Variant が色の条件を満たし、別の Variant がサイズの条件を満たす組み合わせは、一致にしません。

検索は `attribution_token` を返します。behavior のイベントがそのトークンを付けて届きます。詳細は [behavior](behavior.md) です。

RatingSummary は review が公開レビューから作り、search に渡します。詳細は [review](review.md) です。

## 後回し

MerchandisingRule（pin、boost、bury、exclude）は後回しです。行動イベントによる順位付けも、今は入れません。

## 現行スキャフォールド

現行の SearchService は問い合わせ文字列とページサイズだけを受けます。結果は catalog の Product メッセージです。検索の読み取りは PostgreSQL です。OpenSearch への投入は worker が行います。SearchConfig、SynonymGroup、SearchPlan、Variant 単位の一致はありません。
