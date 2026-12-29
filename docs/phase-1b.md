# Phase 1B

Start the local infrastructure with `task compose`, apply the Ledger migrations on port 55432, and run `task ledger`. Kong's local proxy is on port 8000.

Each financial table has its own migration. If you applied the earlier combined migration 004, running the current migrations advances the version without recreating those tables or resetting their data.

Provision the sample accounts with the support CLI. The seed inserts Alice with 10000 minor units, the counterparty with -10000, and Bob with zero. These fixture balances have no opening journal entries. Reusing a run ID leaves existing accounts in place.

```sh
task cli -- seed demo

curl -i http://localhost:8000/transactions \
  -H 'Content-Type: application/json' \
  -H 'X-Tenant-ID: hurl-demo' \
  -H 'X-Client-ID: example' \
  -H 'Idempotency-Key: transfer-1' \
  -d '{"type":"transfer","source_account_id":"hurl-demo-alice","destination_account_id":"hurl-demo-bob","asset":"BRL","amount_minor":3500}'
```

Run support commands through `task cli --` using the same local database configuration as the HTTP service. For an existing zero-balance account:

```sh
task cli -- open demo alice 10000 -k seed-alice
```

`open` defaults to BRL and counterparty account `<tenant>-opening`. Set `--asset` or `--counterparty` to override them. Reuse the same `--key` on retry.

Retry a transient or uncertain result with the same idempotency key and command. A definitive refusal is recorded and replayed. Reusing the key with different command data returns 409. The tenant and client headers scope the request within the lab.

Transient database errors and uncertain commits return 503. Unexpected internal errors use the shared Lab error response.

Financial CDC starts in phase 3A.
