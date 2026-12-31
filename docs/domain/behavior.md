# behavior

behavior は支援コンテキストです。加盟店のサイトとウィジェットから届く行動を、追記専用のイベントとして受けます。recommendation はこれらのイベントを消費し、自分用の読み取りモデルを持ちます。

## BehaviorEvent

BehaviorEvent は追記専用です。型は次のいずれかです。

- search
- click
- view
- add_to_cart
- purchase

各型は、その型のフィールドを持ちます。

全型に共通する項目です。

| 項目 | 内容 |
| --- | --- |
| event_id | 送信側が付ける ID。重複排除に使う |
| visitor_id | 訪問者 |
| user_id | 任意。ログイン利用者 |
| occurred_at | 発生時刻 |
| attribution_token | search または recommendation が返し、イベントが付けて送る |
| 商品と Variant | 加盟店向けの受け口では `external_id` |

purchase の送信には秘密APIキーが必要です。公開APIキーは purchase 以外の行動イベントを送れます。詳細は [tenancy](tenancy.md) です。

## 現行スキャフォールド

行動イベントの proto、domain、テーブルはありません。
