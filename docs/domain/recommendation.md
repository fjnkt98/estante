# recommendation

recommendation はコアです。Placement が、どの戦略で何件返すかを決めます。スコアはバッチで先に計算した読み取りモデルです。ドメインは候補を絞り、足りない分を fallback で埋めます。

## Placement

Placement 集約が持つ項目です。

| 項目 | 内容 |
| --- | --- |
| strategy | `similar`、`bought_together`、`popular` のいずれか |
| count | 返す件数 |
| exclusions | 除外する対象 |
| fallback strategy | 本命の候補が足りないときに使う戦略 |

戦略の意味です。

| strategy | 内容 |
| --- | --- |
| similar | 似ている商品 |
| bought_together | 一緒に買われた商品 |
| popular | 人気の商品。人気の定義は未決 |

スコアの入力と、fallback が取りうる値の集合は未決です。

recommendation は catalog、review、behavior のイベントを消費し、自分用の読み取りモデルを持ちます。catalog の Product を直接は更新しません。

検索と同様に `attribution_token` を返します。behavior のイベントがその値を返します。

## 後回し

個人化は後回しです。

## 現行スキャフォールド

レコメンドの proto、domain、テーブルはありません。
