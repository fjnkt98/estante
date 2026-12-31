# 利用量の計測

請求用の利用量は、リクエストのたびに構造化ログへ 1 件書きます。リアルタイム集計はしません。後からバッチで集計します。集計の単位は [domain/billing.md](domain/billing.md) です。コードは初期スキャフォールドのままです。

## 記録

backend の gRPC interceptor が全ゲートウェイの RPC を対象にします。1 リクエストにつき 1 件です。

合意した項目です。

| 項目 | 内容 |
| --- | --- |
| `kind` | `usage`。診断ログと分ける |
| `event_id` | イベントの一意 ID |
| `tenant_id` | 認証できたテナント。できないときは空 |
| `project_id` | キーが属する Project。合意したモデルで足す。現行ログにはない |
| `rpc` | gRPC のフルメソッド名 |
| `status` | gRPC status |
| `occurred_at` | 記録時刻 |

診断ログとは別の logger に書きます。OpenTelemetry のサンプリング対象にしません。trace が落ちても usage は残します。資格情報は書きません。

現行スキャフォールドの interceptor は `tenant_id` までを書きます。`project_id` は出しません。interceptor のパッケージ名は `metering` です。イベントの型は billing コンテキストにあります。

## 集計

UsageRecord は Project、RPC、日ごとに件数を出します。同じ `event_id` は 1 回だけ数えます。遅れて届いたイベントは、その `occurred_at` の日に入れます。日を閉じたあとに届いた分は、次の実行で同じ日を再計算します。再計算は冪等です。

請求対象の既定は成功したリクエストだけです。失敗も数えるかは集計側の設定です。記録自体は成功も失敗も残します。development の Project も請求対象です。無料枠は Plan が持ちます。

現行の domain は時間窓の切り出しを持ち、既定は 1 時間です。テナント単位です。日次かつ Project 単位への変更は、まだコードに入っていません。[ADR 0009](adr/0009-log-based-metering.md) は初期決定として、テナント、RPC、時間窓での集計を残しています。

## AWS と手元

AWS では usage ログを CloudWatch Logs から Firehose などで S3 に置き、日次バッチが読みます。手元ではプロセスの標準出力をファイルに落とし、同じ集計規則を後から適用します。初期スライスは interceptor の出力までです。
