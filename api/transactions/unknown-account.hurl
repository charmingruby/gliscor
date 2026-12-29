POST {{ kong_url }}/transactions
Content-Type: application/json
X-Tenant-ID: hurl-{{ run_id }}
X-Client-ID: hurl
Idempotency-Key: unknown-account
{
  "type": "transfer",
  "source_account_id": "hurl-{{ run_id }}-alice",
  "destination_account_id": "hurl-{{ run_id }}-missing",
  "asset": "BRL",
  "amount_minor": 1000
}
HTTP 422
[Asserts]
jsonpath "$.code" == "account_not_found"
