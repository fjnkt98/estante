# billing

billing は汎用コンテキストであり、コントロールプレーンの一部です。Plan、Subscription、UsageRecord、Invoice を持ちます。現行の backend パッケージ `usage` は、このコンテキストに対応します。

## Plan

Plan は価格と込みの利用量を持ちます。内容は変えません。変えるときは新しい版を作ります。無料枠があるなら Plan が持ちます。

## Subscription

Subscription は Tenant と Plan を結びます。期間と status を持ちます。status が取りうる値は未決です。

## UsageRecord

UsageRecord は Project、RPC、日ごとに集計します。usage ログには `project_id` を足します。記録の経路は [metering.md](../metering.md) です。

development の Project も請求対象です。請求しない枠は Plan の無料枠で表します。

## Invoice

Invoice は `draft` から `finalized` になります。finalized の Invoice は変えません。

## 現行スキャフォールド

usage ログは `tenant_id`、`rpc`、`status`、`occurred_at` を持ちます。`project_id` はありません。集計バッチ、Plan、Subscription、Invoice はありません。パッケージ名は `usage` です。
