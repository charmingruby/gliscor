# Phase 1B

Run `task compose` to start the local infrastructure and apply the Ledger migrations, then run `task ledger`. Kong's local proxy is on port 8000.

The schema migrations create accounts (001), transactions (002), posting (003), and idempotency (004). The demo seed (999999) runs last on a fresh lab database. Existing databases with the previous fixture history need a fresh lab stack or a separate data migration. After version 999999 is applied, new migrations with lower versions are picked up on a fresh database.

The seed inserts the demo accounts and an opening transaction that credits `demo-alice` with 10000 minor units and debits `demo-opening` by the same amount. Both accounts start at sequence one. `demo-bob` starts at zero.

The [Hurl request](../api/ledger/post-transaction-v1.hurl) documents the posting operation with its local URL and headers defined internally. After starting the services, execute the call directly:

```sh
hurl api/ledger/post-transaction-v1.hurl
```

Edit its variables and payload for the intended transaction. This call persists financial postings; it does not run a test scenario.

Retry a transient or uncertain result with the same idempotency key and command. A definitive refusal is recorded and replayed. Reusing the key with different command data returns 409. The tenant and client headers scope the request within the lab.

Uncertain commits return 503. Other database failures use the shared Lab internal error response.

Financial CDC starts in phase 3A.
