# ロードマップ

合意したドメインモデルは [domain.md](domain.md) です。次の段階は DB スキーマです。このページは実装の順です。コードは初期スキャフォールドのままです。

実装の順は次のとおりです。

1. カタログ投入と検索
2. レビュー
3. イベントとレコメンド

カタログは Product と Variant の upsert、検索は SearchConfig と OpenSearch の本検索を含みます。レビューは Review、ReviewPolicy、RatingSummary です。イベントは behavior の BehaviorEvent です。レコメンドは Placement と、バッチで先に計算したスコアです。

初期スライスは 1 の入口です。SKU 単位の商品作成と取得、最小の検索、outbox から OpenSearch への投入まで動きます。利用量はリクエストごとに usage ログへ出します。集計バッチ、コントロールプレーンの proto、キーキャッシュ、Project はまだありません。

その後に、OpenSearch の kuromoji を使う本検索、一括投入（ImportJob）、レビュー、行動イベント、similar、bought_together、popular によるレコメンドを足します。MerchandisingRule、Variant の価格と在庫の部分更新、レビュー画像、加盟店からの返信、個人化は後回しです。支払い連携はコントロールプレーンの後です。
