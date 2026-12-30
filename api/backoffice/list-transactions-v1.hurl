GET {{kong_url}}/backoffice/transactions
X-Tenant-ID: {{tenant_id}}
[Options]
variable: kong_url=http://localhost:8001
variable: tenant_id=demo
[QueryStringParams]
account_id: demo-alice
type: transfer
limit: 25
