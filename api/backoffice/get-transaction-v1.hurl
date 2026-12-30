GET {{kong_url}}/backoffice/transactions/{{transaction_id}}
X-Tenant-ID: {{tenant_id}}
[Options]
variable: kong_url=http://localhost:8001
variable: tenant_id=demo
variable: transaction_id="replace-with-transaction-id"
