# tenancy

tenancy は汎用コンテキストであり、コントロールプレーンの一部です。Tenant、Project、ApiKey を持ちます。ブラウザアプリの `apps/console` とは別です。

## Tenant

Tenant 集約はメンバーを持ちます。ロールは `owner`、`admin`、`member` です。owner は 1 人以上必要です。member は所属する Tenant の全 Project を操作できます。

コンソール利用者の認証は Cognito の JWT です。所属の持ち方は [auth.md](../auth.md) を見てください。現行スキャフォールドはメンバーを `tenant_id` と Cognito の `sub` で持ちます。

Tenant の作成は、認証済みのコンソール利用者が表示名だけを渡して行います。作った人が owner になります。slug は表示名から作ります。手順は [onboarding.md](../onboarding.md) です。

## Project

Project 集約が持つ項目です。

| 項目 | 内容 |
| --- | --- |
| 種類 | `production` または `development`。作成後は変えない |
| 言語 | `ja` または `en`。作成後は変えない |
| 通貨 | `JPY` または `USD`。作成後は変えない |

オンボーディングの最初の Project は `development` です。

ProjectCreated は Catalog、SearchConfig、ReviewPolicy を初期化します。

Catalog、SearchConfig、ReviewPolicy、SynonymGroup、Placement、ApiKey は Project に閉じます。

## ApiKey

ApiKey は 1 つの Project に閉じます。

| 項目 | 内容 |
| --- | --- |
| 種類 | 秘密APIキーまたは公開APIキー |
| scopes | `catalog:read`、`catalog:write`、`*` |
| 有効期限 | 期限 |
| 失効 | 失効したかどうか |

平文は発行時に一度だけ見せます。保存するのはハッシュです。

公開APIキーは行動イベントを送れます。purchase は送れません。秘密APIキーは purchase を送れます。レビューの投入にも秘密APIキーを使います。

## 現行スキャフォールド

Project はありません。API キーと公開キーはテナントに紐づきます。公開キーは書き込み不可です。秘密キーと公開キーは別テーブルです。カスタムゲートウェイのテナント固定は起動時の `ESTANTE_TENANT_ID` です。ゲートウェイトークンは置きません。proto サービス名は `TenancyService` です。
