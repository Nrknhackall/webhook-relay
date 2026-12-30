# webhook-relay

Webhookのエンドポイント登録、メッセージ受付、受付内容の確認を試せるGo製プロトタイプです。`POST /v1/messages`で受け取ったJSON payloadを配信レコードに保存し、同じ`Idempotency-Key`の再送では最初のレコードを返します。

## 現在の実装範囲

- エンドポイントと配信レコードはプロセス内メモリに保存されます。プロセスを再起動すると消えます。
- メッセージは受付・記録されますが、登録先へのWebhook送信は実装されていません。
- `secret`は登録時にメモリへ保存されますが、現在は署名に使われません。
- 永続キュー、ワーカー、再試行、デッドレターは未実装です。`POST /v1/deliveries/{id}/replay`は状態を`PENDING`へ戻すだけです。

このAPIには認証がなく、`GET /v1/deliveries`は受付payloadを返します。サーバーは全インターフェースで待ち受けるため、信頼できる開発環境で合成データだけを使い、外部ネットワークに公開しないでください。本番配信に使うには、[SECURITY.md](SECURITY.md)に記載したSSRF対策、HTTPS制約、送信先allowlist、本文サイズ制限に加えて、認証とpayloadへのアクセス制御が必要です。

## 起動

```bash
go test ./...
go run ./cmd/relay
curl -fsS http://localhost:4201/health
```

既定のポートは`4201`です。`PORT`環境変数で変更できます。

## ローカルで受付を試す

最初にエンドポイントを登録します。URLは現在のプロトタイプでは送信に使われません。

```bash
curl -sS -X POST http://localhost:4201/v1/endpoints \
  -H 'content-type: application/json' \
  -d '{"url":"https://example.test/hooks","secret":"local-demo-secret"}'
```

レスポンスの`id`を使い、メッセージを登録します。

```bash
curl -sS -X POST http://localhost:4201/v1/messages \
  -H 'content-type: application/json' \
  -H 'Idempotency-Key: invoice-event-1' \
  -d '{"endpointId":"<endpoint-id>","event":"invoice.created","payload":{"invoiceId":"inv-123","total":42}}'
```

受付内容とpayloadは次のAPIで確認できます。

```bash
curl -sS http://localhost:4201/v1/deliveries
```

同じidempotency keyで異なるpayloadを送っても、新しいレコードは作られず、最初に受付けたpayloadが返ります。

## API

- `GET /v1/endpoints` — 登録済みエンドポイント一覧
- `POST /v1/endpoints` — URLとsecretを登録
- `POST /v1/messages` — payloadを保存し、`Idempotency-Key`で重複受付を防止
- `GET /v1/deliveries` — メモリ上の受付レコード一覧
- `POST /v1/deliveries/{id}/replay` — レコードを`PENDING`へ戻す

サポートしないHTTPメソッドには`405 Method Not Allowed`と`Allow`ヘッダーを返します。

## テスト

```bash
go test ./...
```
