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

コンソールのログインは認可コード + PKCE です。フロントは oidc-client-ts を使います。要求するスコープは `openid` だけです。Cognito がメールを持ち、estante はメールもパスワードも持ちません。初回と復帰はメールの一時コードです。送信は Amazon SES です。以降のログインはパスキーです。詳細は [onboarding.md](onboarding.md) です。所属とロールは PostgreSQL に `sub` で持ちます。ロールは `owner`、`admin`、`member` です。Tenant には owner が 1 人以上必要です。member は所属する Tenant の全 Project を操作できます。

キーの scopes は `catalog:read`、`catalog:write`、`*` です。owner の請求 action は `billing.read` です。Invoice の確定は日次バッチが行い、コンソール操作ではありません。

現行スキャフォールドでは、秘密キーと公開キーはテナントに紐づきます。公開キーは書き込み不可です。Project も `project_id` もありません。Project 単位のスコープはまだ実装していません。

## 認可

presentation の RPC は `auth.Allow(principal, action)` を呼びます。拒否は `PermissionDenied` です。ロールやキーのスコープの分岐はハンドラに置きません。後から足す RPC も同じ表を使います。

コンソール利用者はキーのスコープを見ません。以前の `KindUser` によるスコープ bypass は、ロール判定に置き換えました。空または未知のロールは `tenancy.get_me` と `tenancy.create_tenant` 以外を拒否します。`tenancy.get_me` と `tenancy.create_tenant` は TenantID が無くても、認証済みのコンソール利用者なら許可します。

| action | owner | admin | member | 秘密APIキー | 公開APIキー |
| --- | --- | --- | --- | --- | --- |
| `tenancy.get_me` | 可 | 可 | 可 | 不可 | 不可 |
| `tenancy.create_tenant` | 可 | 可 | 可 | 不可 | 不可 |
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
| `CreateTenant` | `tenancy.create_tenant` |
| `CreateProject` | `project.create` |

## カスタムゲートウェイのテナント固定

カスタムゲートウェイは 1 テナントに固定します。固定は起動時の `ESTANTE_TENANT_ID` で行い、リクエストからテナントを受け取りません。オプション定義を持たない加盟店は、このゲートウェイで catalog の Product と Variant に合わせます。

信頼できる拒否はバックエンドで行います。

1. カスタムゲートウェイは起動時の `ESTANTE_TENANT_ID` を `x-estante-gateway-tenant-id` として必ず付ける
2. バックエンドは metadata の UUID を固定テナントとして読む。DB は引かない
3. リクエストの API キー、公開キー、JWT から得たテナントが固定テナントと違えば `PermissionDenied` を返す
4. 固定テナントが無いリクエストは、標準ゲートウェイと同じく資格情報のテナントで処理する
5. 固定テナントの UUID が不正、または nil UUID なら `InvalidArgument` を返す
6. 固定があるのに資格情報からテナントが決まらないときは `PermissionDenied` を返す
7. `X-Estante-Tenant-Id` はコンソール利用者の選択テナントであり、固定を上書きしない

カスタムゲートウェイのプロセスは `ESTANTE_TENANT_ID` を必須にしています。標準ゲートウェイはこの metadata を付けません。クライアントが同じヘッダを送っても、標準ゲートウェイは転送しません。本番ではバックエンドの gRPC をゲートウェイからだけ到達可能にします。

他テナントの API キーを Acme ゲートウェイに送ると、バックエンドが拒否します。ゲートウェイ自身がキーを解釈して弾く方式にはしません。解釈の正はバックエンドです。
