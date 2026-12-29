POST {{ kong_url }}/transactions
Content-Type: application/json
X-Tenant-ID: hurl-{{ run_id }}
X-Client-ID: hurl
Idempotency-Key: replay
{
  "type": "transfer",
  "source_account_id": "hurl-{{ run_id }}-alice",
  "destination_account_id": "hurl-{{ run_id }}-bob",
  "asset": "BRL",
  "amount_minor": 1000
}
HTTP 201
[Captures]
transaction_id: jsonpath "$.transaction_id"
committed_at: jsonpath "$.committed_at"

POST {{ kong_url }}/transactions
Content-Type: application/json
X-Tenant-ID: hurl-{{ run_id }}
X-Client-ID: hurl
Idempotency-Key: replay
{
  "type": "transfer",
  "source_account_id": "hurl-{{ run_id }}-alice",
  "destination_account_id": "hurl-{{ run_id }}-bob",
  "asset": "BRL",
  "amount_minor": 1000
}
HTTP 201
[Asserts]
jsonpath "$.transaction_id" == "{{ transaction_id }}"
jsonpath "$.committed_at" == "{{ committed_at }}"
