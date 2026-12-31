# 技術スタック

合意した道具と、このリポジトリでの使い方です。

## API とバックエンド

- 契約は protobuf と buf
- サーバは grpc-go
- REST は grpc-gateway
- 入力検証は protovalidate
- エラーは gRPC status
- DB は pgx と sqlc
- マイグレーションは dbmate。スキーマのダンプは `backend/db/schema.sql`
- ログは log/slog。trace ID を同じ行に出す
- 計装は OpenTelemetry。export は OTLP
- テストは標準の testing と、必要なとき testcontainers-go

## ゲートウェイ

- 標準ゲートウェイは grpc-gateway を Echo v5 に載せる
- テナントゲートウェイは Echo v5 で手書きする
- 共有コードは `gateways/pkg`

## フロントエンド

- pnpm workspace
- console は React、Vite、TanStack Router 相当の画面分割、TanStack Query、Tailwind CSS、React Hook Form
- API クライアントは proto から出した OpenAPI を Orval で生成する
- ウィジェットは Lit と Shadow DOM
- 単体テストは Vitest
- lint は Oxlint

console の本番配置先は S3 と CloudFront です。このリポジトリではまだ配置しません。

初期スライスでは shadcn/ui のコンポーネント一式と Playwright は入れていません。画面は Tailwind の素の要素です。E2E は curl とブラウザの手動確認です。後続で足します。

## データと AWS

- PostgreSQL が正。目標は RDS
- OpenSearch と kuromoji。目標は Amazon OpenSearch Service
- 変更の伝播は transactional outbox、SQS、worker
- 取り込みファイルは S3
- 手元の S3、SQS、Cognito、SES は Floci
- Cognito のメール一時コードは Amazon SES が送る
- PostgreSQL と OpenSearch は本物のコンテナ

LocalStack は 2026 年 3 月以降トークンが必要なので使いません。公式の AWS Emulator は compose と CORS の制約があるので使いません。

## 開発道具

- mise の monorepo でツール、タスク、開発用の環境変数
- Terraform
- GitHub Actions
- Renovate
- 生成コードはコミットし、CI で差分を見る
- Conventional Commits
- squash merge
