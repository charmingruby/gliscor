POST {{ kong_url }}/transactions
Content-Type: application/json
X-Tenant-ID: hurl-{{ run_id }}
X-Client-ID: hurl
{
  "type": "transfer",
  "source_account_id": "hurl-{{ run_id }}-alice",
  "destination_account_id": "hurl-{{ run_id }}-bob",
  "asset": "BRL",
  "amount_minor": 1000
}
HTTP 400
[Asserts]
jsonpath "$.code" == "invalid_context_headers"
