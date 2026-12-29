POST {{ kong_url }}/transactions
Content-Type: application/json
X-Tenant-ID: hurl-{{ run_id }}
X-Client-ID: hurl
Idempotency-Key: conflict
{
  "type": "transfer",
  "source_account_id": "hurl-{{ run_id }}-alice",
  "destination_account_id": "hurl-{{ run_id }}-bob",
  "asset": "BRL",
  "amount_minor": 1000
}
HTTP 201

POST {{ kong_url }}/transactions
Content-Type: application/json
X-Tenant-ID: hurl-{{ run_id }}
X-Client-ID: hurl
Idempotency-Key: conflict
{
  "type": "transfer",
  "source_account_id": "hurl-{{ run_id }}-alice",
  "destination_account_id": "hurl-{{ run_id }}-bob",
  "asset": "BRL",
  "amount_minor": 1001
}
HTTP 409
[Asserts]
jsonpath "$.code" == "idempotency_key_conflict"
