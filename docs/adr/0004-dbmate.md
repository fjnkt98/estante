# マイグレーションは dbmate にする

## ステータス

採用

## 背景

PostgreSQL のスキーマ変更を SQL のまま管理したいです。

## 決定

dbmate を使います。マイグレーションは `backend/db/migrations` です。ロール `estante` と `estante_worker` も最初のマイグレーションが作ります。プロトタイピング中は、最初のマイグレーションファイルを直接直します。`mise run //backend:migrate` は適用のあと、スキーマを `backend/db/schema.sql` に書きます。sqlc はマイグレーションを読みます。

## 捨てた案

goose は捨てました。合意した道具は dbmate です。
