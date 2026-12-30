# 可観測性は OpenTelemetry にする

## ステータス

採用

## 背景

ゲートウェイ、backend、worker が別プロセスです。1 リクエストを後から追える必要があります。

## 決定

計装と伝播は OpenTelemetry と W3C Trace Context です。export は OTLP です。AWS では ADOT から CloudWatch と X-Ray に送ります。手元は Jaeger を任意で起動します。domain は計装しません。span にはテナント ID を付け、資格情報は付けません。メトリクスラベルにテナント ID は使いません。

## 捨てた案

ベンダー固有の SDK をアプリに直接入れる案は捨てました。collector で送り先を替えられなくなります。メトリクスにテナントを載せる案も捨てました。系列数がテナント数に比例します。
