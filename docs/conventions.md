# 開発の約束

## エージェント

このリポジトリの開発は、既定で pstack を使います。作業の進め方は poteto-mode に従います。

## タスク

- コマンドは mise のタスクに書く
- シェルスクリプトは置かない。既存ツール、Go のテスト、短いインラインのコマンドで足りる
- ルートの `mise.toml` は monorepo root。道具と環境変数はルートだけが持つ
- サブディレクトリの `mise.toml` にはタスクだけを書く
- 生成は `mise run generate`。`//api:generate`、`//backend:generate`、`//packages/client:generate` の順に走る
- proto の生成は `buf generate`。プラグインは BSR の remote plugin で、版は `api/buf.gen.yaml` に固定する
- lint は道具ごとに `lint:<tool>`。まとめて走らせるときは `mise run lint`
- `lint:go` は `go mod tidy -diff` のあと `golangci-lint run ./...` を走らせる
- `lint:action` は `actionlint` と `pinact run --check` を走らせる
- `lint:terraform` は `infra/local` で `terraform fmt -check` と `tflint` を走らせる
- 整形は `fmt:go` と `//infra/local:fmt:terraform`
- 既知の脆弱性は `mise run vuln`。CI では lint の次の独立した step で走らせる
- 手元のプロセスは `mise run //backend:api` のようにタスクから起動する

## 環境変数

- 開発とテストの環境変数は mise だけが持つ。`.env` は使わない
- アプリは urfave/cli の flag 経由でプロセスの環境変数を読む
- 手元の固定値は、ルートの `mise.toml` の `[env]` に書く
- Terraform のあとで決まる Cognito の ID とキュー URL、それに個人の上書きは、コミットしないルートの `mise.local.toml` に書く
- `mise.local.toml` は `mise run //backend:local-env` が書く
- 本物の秘密はコミットしない。CI だけの値、たとえば `GITHUB_TOKEN` は workflow に置く

## コミットと PR

- Conventional Commits を使う
- マージは squash
- 生成コードはコミットする
- CI が生成物の差分を落とす
- CI は `push` だけで動かす。ブランチへ push すれば PR のコミットにも check が付く
- `docs/` だけを変えた push では CI は動かない。`docs/` 以外のファイルも変えた push では動く
- `pull_request` は使わない。fork からの実行や、権限の広い token と組み合わさった事故を避ける
- `pull_request_target` は使わない。信頼できないコードを、書き込み権限のある token で動かしてしまう
- workflow の action は pinact で SHA に固定する。確認は `mise run lint:action`
- CI の lint には既定の `GITHUB_TOKEN` だけを渡す。`pinact run --check` が匿名の API 制限で落ちないようにする

## Go

- モジュールはリポジトリ直下の 1 つ。生成コードを backend と gateways が共有する
- 層は `domain`、`usecase`、`presentation`、`repository`
- 層のディレクトリはサブドメインで止める。例は `backend/internal/domain/catalog/*.go`
- それより深いディレクトリは作らない。分割はファイルで行う
- パッケージ内のファイル境界は、必要になったら declscope を入れる。今は入れない
- domain は I/O を持たない。時計と ID は引数で渡す。telemetry も domain に置かない
- ID は UUIDv7 だけを使う。`uuid.New()` の v4 には落とさない
- usecase はポートに依存し、単体テストでは偽物を渡す
- テストの判定は testify の `require` と `assert` を使う
- slice、map、検索の処理は、短くなるときに `github.com/samber/lo` を使う
- domain でも lo を使ってよい。副作用や非決定的な helper は domain に置かない
- Go のコマンドは urfave/cli v3 で書く
- 環境変数は flag の `Sources: cli.EnvVars(...)` から読む。アプリコードで `os.Getenv` と `os.LookupEnv` は使わない
- AWS SDK と OpenTelemetry には、読んだ値を明示して渡す
- `LoadDefaultConfig` は資格情報が空のとき、共有設定ファイルと IMDS をまだ見る。そこは SDK の既定動作として残す

層の依存は golangci-lint の depguard で見る。ディレクトリの深さは `//backend:lint:layout` で見る。`os.Getenv` は forbidigo で落とす。第一者の Go は `encoding/json/v2` を使う。`encoding/json` は depguard で落とす。`api/gen` の grpc-gateway 生成物は対象外。

## TypeScript

console も同じ考えを薄く当てる。

- `domain` は入力の正規化と検証だけを持つ
- `usecase` はリポジトリのポートを受け取る
- `presentation` は props を描く
- `repository` は Orval クライアントと OIDC を包む
- 組み立ては `app` が行う

フロントにサーバと同じ儀式は置かない。画面が小さいうちは、ポートは usecase が必要とする関数の集まりで足りる。境界は dependency-cruiser で見る。Oxlint は境界を見ない。

## 手元の AWS

S3、SQS、Cognito、SES は Floci を使う。エンドポイントは環境変数で切り替える。
