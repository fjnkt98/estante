# 手元の AWS は Floci にする

## ステータス

採用

## 背景

S3、SQS、Cognito を手元で動かしたいです。PostgreSQL と OpenSearch は本物のコンテナで足ります。

## 決定

Floci で S3、SQS、Cognito だけを動かします。エンドポイントは環境変数です。

## 捨てた案

LocalStack は 2026 年 3 月以降トークンが必要なので捨てました。公式 AWS Emulator は compose と CORS の制約があるので捨てました。
