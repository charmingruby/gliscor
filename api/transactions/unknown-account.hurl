POST http://localhost:8000/transactions
Content-Type: application/json
X-Tenant-ID: demo
X-Client-ID: hurl
Idempotency-Key: unknown-account
{
  "type": "transfer",
  "source_account_id": "demo-alice",
  "destination_account_id": "demo-missing",
  "asset": "BRL",
  "amount_minor": 1000
}
HTTP 422
[Asserts]
jsonpath "$.code" == "account_not_found"
