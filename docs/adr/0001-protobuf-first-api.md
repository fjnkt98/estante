# protobuf を API の正にする

## ステータス

採用

## 背景

backend は gRPC を話し、外部には REST も必要です。契約の正を 1 つにしたいです。

## 決定

API は protobuf で定義します。backend は gRPC だけを公開します。REST は grpc-gateway が出します。検証は protovalidate、エラーは gRPC status です。

## 捨てた案

OpenAPI を先に書く案は捨てました。gRPC と REST で契約が二重になります。OpenAPI は proto から生成し、Orval の入力にします。
