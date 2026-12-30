GET {{kong_url}}/backoffice/accounts/{{account_id}}
X-Tenant-ID: {{tenant_id}}
[Options]
variable: kong_url=http://localhost:8001
variable: tenant_id=demo
variable: account_id=demo-alice
