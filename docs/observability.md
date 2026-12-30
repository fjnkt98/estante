# 可観測性

estante は OpenTelemetry でトレース、メトリクス、ログを揃えます。初期スライスは、ゲートウェイから backend までのトレース伝播を実装しています。

## 伝播

入口の HTTP は W3C Trace Context を受け取ります。ゲートウェイは同じ context を gRPC metadata に載せて backend に渡します。backend は DB と OpenSearch の呼び出しを同じ trace の子 span にします。

商品作成のあと、outbox 行に `traceparent` を残し、SQS メッセージ属性でも運びます。worker はその context を復元して処理します。この outbox 伝播は設計上の必須経路で、初期スライスではまだ書いていません。

baggage に資格情報は載せません。

## 計装する場所

| 層 | 計装 |
| --- | --- |
| domain | しない。純粋関数のままにする |
| presentation | HTTP と gRPC の入口。認証後に `estante.tenant_id` を span に付ける |
| usecase | ユースケース単位の span |
| repository | DB、SQS、OpenSearch 呼び出しの span |

span に API キー、公開キー、JWT、ゲートウェイトークンは書きません。

## メトリクス

メトリクスのラベルに `tenant_id` や商品 ID は使いません。テナント数と商品数が増えると系列が爆発します。テナントはトレースとログで追います。メトリクスはサービス名、RPC 名、status 程度に留めます。

## ログ

backend の RPC ログは slog の JSON です。`trace_id` と `span_id` を同じ行に出します。ログ本文に資格情報は書きません。

請求用の usage ログは診断ログと別です。`kind=usage` で分けます。OpenTelemetry のサンプリングでは落としません。詳細は [metering.md](metering.md) です。

## 送り先

アプリは OTLP で collector に送ります。AWS の目標は ADOT collector から CloudWatch と X-Ray です。

手元の collector は任意です。

```bash
docker compose --profile otel up -d
export OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
export OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf
```

Jaeger UI は `http://localhost:16686` です。`OTEL_EXPORTER_OTLP_ENDPOINT` が空なら、プロセスは export しません。伝播用の propagator だけ入れます。
