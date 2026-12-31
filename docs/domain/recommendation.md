# recommendation

recommendation はコアです。Placement が、どの戦略で何件返すかを決めます。スコアはバッチで先に計算した読み取りモデルです。ドメインは候補を絞り、足りない分を fallback で埋めます。

## Placement

Placement は Project に属します。1 つの Project は Placement を複数持てます。たとえば商品詳細の下に出す枠です。

| 項目 | 内容 |
| --- | --- |
| 戦略 | `similar`、`bought_together`、`popular` のいずれか |
| 件数 | 返す件数 |
| 除外 | 除外する対象 |
| fallback | 指定した戦略の候補が足りないときに使う戦略。取りうる値は同じ 3 つ |

戦略とスコアの入力です。

| 戦略 | 内容 | スコアの入力 |
| --- | --- | --- |
| similar | 似ている商品 | 商品の属性 |
| bought_together | 一緒に買われた商品 | 共起 |
| popular | 人気の商品 | 人気 |

recommendation は catalog と behavior のイベントを消費し、自分用の読み取りモデルを持ちます。catalog の Product は直接更新しません。参照は内部 UUID です。catalog のイベントは、持っている版より新しいものだけを適用します。

レコメンドは `attribution_token` を返します。behavior のイベントがそのトークンを付けて届きます。

## 後回し

個人化は後回しです。

## 現行スキャフォールド

レコメンドの proto、domain、テーブルはありません。
