POST {{kong_url}}/transactions
Content-Type: application/json
X-Tenant-ID: demo
X-Client-ID: hurl
[Options]
variable: kong_url=http://localhost:8000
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
