POST {{ kong_url }}/transactions
Content-Type: application/json
X-Tenant-ID: hurl-{{ run_id }}
X-Client-ID: hurl
Idempotency-Key: replay-decline
{
  "type": "transfer",
  "source_account_id": "hurl-{{ run_id }}-alice",
  "destination_account_id": "hurl-{{ run_id }}-bob",
  "asset": "BRL",
  "amount_minor": 1000000
}
HTTP 422
[Asserts]
jsonpath "$.code" == "insufficient_funds"

POST {{ kong_url }}/transactions
Content-Type: application/json
X-Tenant-ID: hurl-{{ run_id }}
X-Client-ID: hurl
Idempotency-Key: replay-decline
{
  "type": "transfer",
  "source_account_id": "hurl-{{ run_id }}-alice",
  "destination_account_id": "hurl-{{ run_id }}-bob",
  "asset": "BRL",
  "amount_minor": 1000000
}
HTTP 422
[Asserts]
jsonpath "$.code" == "insufficient_funds"
