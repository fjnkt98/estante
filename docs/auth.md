# 認証とテナント

認証と認可はバックエンドが行います。ゲートウェイは資格情報を gRPC metadata に載せて転送するだけです。キーと Project のモデルは [domain/tenancy.md](domain/tenancy.md) です。認可は `auth.Allow` と権限表で実装しています。キーはまだテナント単位です。Project も `project_id` もありません。

## 主体

合意したモデルです。

| 主体 | 資格情報 | テナントの決まり方 |
| --- | --- | --- |
| サーバ間 | 秘密APIキー。平文は発行時に一度だけ見せ、保存はハッシュ | キーが属する 1 つの Project |
| ウィジェット | 公開APIキー | キーが属する 1 つの Project。purchase 以外の行動イベントは送れる |
| コンソール利用者 | Cognito の JWT。Go は golang-jwt と keyfunc で検証する | `sub` の Tenant 所属。複数所属なら `X-Estante-Tenant-Id` |
| レビュー | 加盟店サーバの秘密APIキー | キーが属する 1 つの Project。投稿者の認証は加盟店が行う |

purchase の行動イベントは秘密APIキーが必要です。

コンソールのログインは認可コード + PKCE です。フロントは oidc-client-ts を使います。所属とロールは PostgreSQL に `sub` で持ちます。ロールは `owner`、`admin`、`member` です。Tenant には owner が 1 人以上必要です。

現行スキャフォールドでは、秘密キーと公開キーはテナントに紐づきます。公開キーは書き込み不可です。Project も `project_id` もありません。Project 単位のスコープはまだ実装していません。

## 認可

presentation の RPC は `auth.Allow(principal, action)` を呼びます。拒否は `PermissionDenied` です。ロールやキーのスコープの分岐はハンドラに置きません。後から足す RPC も同じ表を使います。

コンソール利用者はキーのスコープを見ません。以前の `KindUser` によるスコープ bypass は、ロール判定に置き換えました。空または未知のロールは `tenancy.get_me` 以外を拒否します。`tenancy.get_me` は TenantID が無くても、認証済みのコンソール利用者なら許可します。

| action | owner | admin | member | 秘密APIキー | 公開APIキー |
| --- | --- | --- | --- | --- | --- |
| `tenancy.get_me` | 可 | 可 | 可 | 不可 | 不可 |
| `members.manage` | 可 | 不可 | 不可 | 不可 | 不可 |
| `billing.read` | 可 | 不可 | 不可 | 不可 | 不可 |
| `project.create` | 可 | 可 | 不可 | 不可 | 不可 |
| `keys.manage` | 可 | 可 | 不可 | 不可 | 不可 |
| `config.write` | 可 | 可 | 不可 | 不可 | 不可 |
| `review.moderate` | 可 | 可 | 不可 | 不可 | 不可 |
| `catalog.read` | 可 | 可 | 可 | `catalog:read` または `catalog:write` または `*` | `catalog:read` または `catalog:write` または `*` |
| `catalog.write` | 可 | 可 | 可 | `catalog:write` または `*` | 不可 |
| `search` | 可 | 可 | 可 | `catalog:read` または `catalog:write` または `*` | `catalog:read` または `catalog:write` または `*` |
| `review.read` | 可 | 可 | 可 | `catalog:read` または `catalog:write` または `*` | `catalog:read` または `catalog:write` または `*` |
| `recommendation.read` | 不可 | 不可 | 不可 | `catalog:read` または `catalog:write` または `*` | `catalog:read` または `catalog:write` または `*` |
| `review.write` | 不可 | 不可 | 不可 | `catalog:write` または `*` | 不可 |
| `behavior.write` | 不可 | 不可 | 不可 | `catalog:write` または `*` | `catalog:read` または `catalog:write` または `*` |
| `behavior.purchase` | 不可 | 不可 | 不可 | `catalog:write` または `*` | 不可 |

公開APIキーの `behavior.write` は purchase 以外のショッパーイベントです。未知の主体種別と未知の action は拒否します。

現行の RPC と action の対応です。

| RPC | action |
| --- | --- |
| `CreateProduct` | `catalog.write` |
| `GetProduct` | `catalog.read` |
| `ListProducts` | `catalog.read` |
| `SearchProducts` | `search` |
| `GetMe` | `tenancy.get_me` |

## カスタムゲートウェイのテナント固定

カスタムゲートウェイは 1 テナントに固定します。固定はゲートウェイの設定値で行い、リクエストからテナントを受け取りません。オプション定義を持たない加盟店は、このゲートウェイで catalog の Product と Variant に合わせます。

信頼できる拒否はバックエンドで行います。

1. カスタムゲートウェイは起動時の `ESTANTE_GATEWAY_TOKEN` を `x-estante-gateway-token` として必ず付ける
2. バックエンドはトークンのハッシュから固定テナントを引く
3. リクエストの API キー、公開キー、JWT から得たテナントが固定テナントと違えば `PermissionDenied` を返す

ゲートウェイがトークンを付け忘れても、標準ゲートウェイと同じく資格情報のテナントで処理します。カスタムゲートウェイのプロセスはトークンを必須にしています。本番ではバックエンドの gRPC をゲートウェイからだけ到達可能にします。

他テナントの API キーを Acme ゲートウェイに送ると、バックエンドが拒否します。ゲートウェイ自身がキーを解釈して弾く方式にはしません。解釈の正はバックエンドです。

ゲートウェイトークンを tenancy のどこに置くかは未決です。現行スキャフォールドはテナント固定のままです。
