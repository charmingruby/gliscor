POST {{kong_url}}/transactions
Content-Type: application/json
X-Tenant-ID: {{tenant_id}}
X-Client-ID: {{client_id}}
Idempotency-Key: {{idempotency_key}}
[Options]
variable: kong_url=http://localhost:8000
variable: tenant_id=demo
variable: client_id=hurl
variable: idempotency_key=reversal-1
variable: original_transaction_id="replace-with-transaction-id"
{
  "type": "reversal",
  "original_transaction_id": "{{original_transaction_id}}",
  "amount_minor": 500
}
