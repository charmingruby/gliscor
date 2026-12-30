POST {{kong_url}}/transactions
Content-Type: application/json
X-Tenant-ID: {{tenant_id}}
X-Client-ID: {{client_id}}
Idempotency-Key: {{idempotency_key}}
[Options]
variable: kong_url=http://localhost:8000
variable: tenant_id=demo
variable: client_id=hurl
variable: idempotency_key=adjustment-1
{
  "type": "adjustment",
  "source_account_id": "demo-opening",
  "destination_account_id": "demo-alice",
  "asset": "BRL",
  "amount_minor": 200
}
