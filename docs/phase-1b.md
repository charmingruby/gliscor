# Phase 1B

Start the local infrastructure with `task compose`, apply the Ledger migrations on port 55432, and run `task ledger`. Kong's local proxy is on port 8000.

Each financial table has its own migration. If you applied the earlier combined migration 004, running the current migrations advances the version without recreating those tables or resetting their data.

For a local example, provision accounts at zero on the primary.

```sql
INSERT INTO accounts (id, tenant_id, asset, opening_counterparty)
VALUES ('opening', 'demo', 'BRL', true),
       ('alice', 'demo', 'BRL', false),
       ('bob', 'demo', 'BRL', false);
```

Open Alice's balance from the Ledger's internal command before sending a transfer.

```sh
task ledger:open TENANT=demo KEY=seed-alice COUNTERPARTY=opening ACCOUNT=alice ASSET=BRL AMOUNT=10000

curl -i http://localhost:8000/transactions \
  -H 'Content-Type: application/json' \
  -H 'X-Tenant-ID: demo' \
  -H 'X-Client-ID: example' \
  -H 'Idempotency-Key: transfer-1' \
  -d '{"type":"transfer","source_account_id":"alice","destination_account_id":"bob","asset":"BRL","amount_minor":3500}'
```

Retry a transient or uncertain result with the same idempotency key and command. A definitive refusal is recorded and replayed. Reusing the key with different command data returns 409. The tenant and client headers scope the request within the lab.

Transient database errors and uncertain commits return 503. Unexpected internal errors use the shared Lab error response.

Run `task ledger:verify` against the primary to verify balanced transactions, balances and contiguous posting sequences. It exits with an error on discrepancies. Financial CDC starts in phase 3A.
