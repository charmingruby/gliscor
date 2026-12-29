POST http://localhost:8000/transactions
Content-Type: application/json
X-Tenant-ID: demo
X-Client-ID: hurl
{
  "type": "transfer",
  "source_account_id": "demo-alice",
  "destination_account_id": "demo-bob",
  "asset": "BRL",
  "amount_minor": 1000
}
HTTP 201
[Asserts]
jsonpath "$.transaction_id" exists
