# 開発の約束

## エージェント

このリポジトリの開発は、既定で pstack を使います。作業の進め方は poteto-mode に従います。

## コミットと PR

- Conventional Commits を使う
- マージは squash
- 生成コードはコミットする
- CI が生成物の差分を落とす
- CI は `push` だけで動かす。ブランチへ push すれば PR のコミットにも check が付く
- `pull_request` は使わない。fork からの実行や、権限の広い token と組み合わさった事故を避ける
- `pull_request_target` は使わない。信頼できないコードを、書き込み権限のある token で動かしてしまう
- workflow の action は pinact で SHA に固定する。確認は `mise run pinact-check`
- CI の pinact には既定の `GITHUB_TOKEN` だけを渡す。匿名の API 制限で落とさない
- `scripts/lint.sh` の pinact は `--no-api` で、SHA と version comment だけを見る

## Go

- モジュールはリポジトリ直下の 1 つ。生成コードを backend と gateways が共有する
- 層は `domain`、`usecase`、`presentation`、`repository`
- 層のディレクトリはサブドメインで止める。例は `backend/internal/domain/catalog/*.go`
- それより深いディレクトリは作らない。分割はファイルで行う
- パッケージ内のファイル境界は、必要になったら declscope を入れる。今は入れない
- domain は I/O を持たない。時計と ID は引数で渡す。telemetry も domain に置かない
- usecase はポートに依存し、単体テストでは偽物を渡す

層の依存は golangci-lint の depguard で見る。ディレクトリの深さは `scripts/check-backend-layout.sh` で見る。

## TypeScript

console も同じ考えを薄く当てる。

- `domain` は入力の正規化と検証だけを持つ
- `usecase` はリポジトリのポートを受け取る
- `presentation` は props を描く
- `repository` は Orval クライアントと OIDC を包む
- 組み立ては `app` が行う

フロントにサーバと同じ儀式は置かない。画面が小さいうちは、ポートは usecase が必要とする関数の集まりで足りる。境界は dependency-cruiser で見る。Oxlint は境界を見ない。

## 手元の AWS

S3、SQS、Cognito は Floci を使う。エンドポイントは環境変数で切り替える。
