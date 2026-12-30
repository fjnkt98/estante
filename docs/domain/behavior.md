# behavior

behavior は支援コンテキストです。店舗サイトとウィジェットから届く行動を、追記専用のイベントとして受けます。search と recommendation はこれらのイベントを消費し、自分用の読み取りモデルを持ちます。search がその読み取りモデルに何を載せるかは未決です。

## BehaviorEvent

BehaviorEvent は追記専用です。型は次のいずれかです。

- search
- click
- view
- add_to_cart
- purchase

各型は、その型専用のフィールドを持ちます。型ごとの固有フィールドは未決です。

全型に共通する項目です。

| 項目 | 内容 |
| --- | --- |
| event_id | 送信側が付ける ID。重複排除に使う |
| visitor_id | 訪問者 |
| user_id | 任意。ログイン利用者 |
| occurred_at | 発生時刻 |
| attribution_token | 任意かどうかは未決。search または recommendation が返し、イベントが返す |

purchase の送信には秘密鍵が必要です。公開キーは purchase 以外の行動イベントを送れます。詳細は [tenancy](tenancy.md) です。

## 現行スキャフォールド

行動イベントの proto、domain、テーブルはありません。
