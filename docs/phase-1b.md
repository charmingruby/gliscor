# Phase 1B

Start the local infrastructure with `task compose`, apply the Ledger migrations on port 55432, and run `task ledger`. Kong's local proxy is on port 8000.

The migrations are ordered as accounts (001), transactions (002), posting (003), and idempotency (004). They describe a fresh lab database. Existing databases with the previous migration history need to be recreated or migrated separately before applying this sequence.

The accounts migration inserts local fixtures for tenant `demo`: `demo-alice` has 10000 minor units, `demo-bob` has zero, and `demo-opening` has -10000. These fixture balances have no opening journal entries.

The [Hurl request](../api/ledger/post-transaction-v1.hurl) documents the posting operation with its local URL and headers defined internally. After starting the services, execute the call directly:

```sh
hurl api/ledger/post-transaction-v1.hurl
```

Edit its variables and payload for the intended transaction. This call persists financial postings; it does not run a test scenario.

Retry a transient or uncertain result with the same idempotency key and command. A definitive refusal is recorded and replayed. Reusing the key with different command data returns 409. The tenant and client headers scope the request within the lab.

Transient database errors and uncertain commits return 503. Unexpected internal errors use the shared Lab error response.

Financial CDC starts in phase 3A.
