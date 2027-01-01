GET {{kong_url}}/accounts/{{account_id}}/balance
X-Tenant-ID: {{tenant_id}}
[Options]
variable: kong_url=http://localhost:8000
variable: tenant_id=demo
variable: account_id=demo-alice
variable: min_seq=1
[QueryStringParams]
min_seq: {{min_seq}}
