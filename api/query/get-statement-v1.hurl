GET {{kong_url}}/accounts/{{account_id}}/statement
X-Tenant-ID: {{tenant_id}}
[Options]
variable: kong_url=http://localhost:8000
variable: tenant_id=demo
variable: account_id=demo-alice
[QueryStringParams]
limit: 25
