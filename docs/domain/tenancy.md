# tenancy

tenancy は汎用コンテキストであり、コントロールプレーンの一部です。Tenant、Project、ApiKey を持ちます。現行の backend パッケージ `console` は、このコンテキストに対応します。ブラウザアプリの `apps/console` とは別です。

## Tenant

Tenant 集約はメンバーを持ちます。ロールは `owner`、`admin`、`member` です。owner は 1 人以上必要です。

コンソール利用者の認証は Cognito の JWT です。所属の持ち方は [auth.md](../auth.md) を見てください。現行スキャフォールドはメンバーを `tenant_id` と Cognito の `sub` で持ちます。

## Project

Project 集約が持つ項目です。

| 項目 | 内容 |
| --- | --- |
| kind | `production` または `development`。作成後は変えない |
| language | 言語。作成後は変えない |
| currency | 通貨。作成後は変えない |

ProjectCreated は Catalog、SearchConfig などを初期化します。初期化する対象の完全な一覧は未決です。ReviewPolicy を含むかどうかも未決です。

データプレーンの Catalog、SearchConfig、ReviewPolicy、ApiKey は Project に閉じます。

## ApiKey

ApiKey は 1 つの Project に閉じます。

| 項目 | 内容 |
| --- | --- |
| 種類 | secret または public |
| scopes | 許可する操作 |
| expiry | 有効期限 |
| revocation | 失効 |

平文は発行時に一度だけ見せます。保存するのはハッシュです。

public キーは行動イベントを送れます。purchase は送れません。secret キーは purchase を送れます。

## 現行スキャフォールド

Project はありません。API キーと公開キーはテナントに紐づきます。公開キーは書き込み不可です。秘密キーと公開キーは別テーブルです。ゲートウェイトークンもあります。ゲートウェイトークンを tenancy に含めるかは未決です。proto サービス名は `ConsoleService` です。
