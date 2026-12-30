# ゲートウェイ

ゲートウェイはステートレスな別プロセスです。DB と検索には触れません。1 リクエストは 1 RPC に対応します。集約も業務ロジックも置きません。

## 標準ゲートウェイ

`gateways/standard` は grpc-gateway を Echo v5 に載せます。パスは proto の `google.api.http` です。

共有処理は `gateways/pkg/gateway` にあります。

- gRPC クライアント
- Authorization、API キー、公開キー、テナント ID の転送
- CORS
- リクエストログ

## テナントゲートウェイを足す

1. `gateways/tenants/<name>/` を作る
2. そのテナント用のゲートウェイトークンを DB に登録する
3. `ESTANTE_GATEWAY_TOKEN` を設定する
4. 手書きの HTTP 形を 1 RPC に写す
5. レスポンスも 1 RPC の結果だけを写す

Acme の例は `gateways/tenants/acme` です。`POST /items` は `CreateProduct`、`GET /items/{id}` は `GetProduct` です。JSON のキーだけが違います。

やってはいけないことは次のとおりです。

- 複数 RPC を 1 リクエストにまとめる
- ゲートウェイで在庫や価格を計算する
- リクエストのテナント ID を信じて固定テナントを上書きする
