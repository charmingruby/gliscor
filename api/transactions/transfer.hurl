POST {{ kong_url }}/transactions
Content-Type: application/json
X-Tenant-ID: hurl-{{ run_id }}
X-Client-ID: hurl
Idempotency-Key: transfer
{
  "type": "transfer",
  "source_account_id": "hurl-{{ run_id }}-alice",
  "destination_account_id": "hurl-{{ run_id }}-bob",
  "asset": "BRL",
  "amount_minor": 1000
}
HTTP 201
[Asserts]
jsonpath "$.transaction_id" exists
jsonpath "$.committed_at" exists
jsonpath "$.account_versions" exists
