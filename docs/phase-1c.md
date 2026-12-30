# Phase 1C — Backoffice reads

Backoffice serves operational reads from the Ledger PostgreSQL standby. Ledger writes to the primary, which streams WAL to the standby asynchronously. Run both Go processes on the host. The standby receives Ledger migrations through replication. Backoffice reads from the standby with SELECT statements and has its own connection pool, capped at eight connections.

Kong serves Ledger on port 8000. A separate Kong instance serves Backoffice on loopback port 8001 using [its own routes](../infra/kong/backoffice.yml). Backoffice binds to loopback on port 4002 by default. If a Docker host cannot route from a container to host loopback, set Backoffice's `BIND_ADDRESS` to the private address reachable by that Docker host. Keep the listener private while authentication is pending.

## Run locally

Start only the infrastructure used by this phase, then migrate the primary.

```sh
docker compose up -d ledger-db ledger-read-db kong kong-backoffice
task mig:up DB_NAME=ledger DB_PORT=55432
```

Once the standby has replayed the migrations, run `task ledger` and `task backoffice` in separate terminals. Port 55433 is the standby. Keep `target_session_attrs=standby&default_transaction_read_only=on` on a local Backoffice database URL override.

Run the [posting call](../api/ledger/post-transaction-v1.hurl) for a transaction ID. Place that ID in the [transaction detail call](../api/backoffice/get-transaction-v1.hurl), then run it with Hurl. The [list](../api/backoffice/list-transactions-v1.hurl) and [account](../api/backoffice/get-account-v1.hurl) calls already use the `demo` fixtures.

## Read contract

| Route | Response |
| --- | --- |
| `GET /backoffice/transactions` | Transaction headers, newest first, and `next_cursor` when another page is available |
| `GET /backoffice/transactions/{transaction_id}` | Transaction header and all postings in a single PostgreSQL statement |
| `GET /backoffice/accounts/{account_id}` | Account identity, asset, balances in minor units, and last posting sequence |

Every request requires `X-Tenant-ID`. The list accepts `account_id`, `type` (`transfer` or `opening`), RFC3339 `from` (inclusive) and `to` (exclusive), and `limit` (default 25, range 1–100). Pass `next_cursor` as `cursor` with the same tenant and filters to continue. The cursor is the last returned transaction ID. Transactions with equal confirmation times are ordered by ID. Detail and account reads return 404 when the record is absent from the tenant's readable replica.

Successful reads include `replica.replay_lsn` and `replica.freshness` (`caught_up`). The service checks that the standby is streaming, has received a WAL sender message within 45 seconds, and has replayed the latest reported and flushed WAL positions. The window measures receiver activity, so an idle Ledger can still be fresh. The position is sampled before the read. Asynchronous replication can leave newer primary commits outside that sample.

Paused or behind replay, missing receiver activity, and replica query failures return HTTP 503 with `replica_not_ready`. Backoffice's direct `/readyz` uses the same check. The service resumes reading after the standby catches up. Ledger commits independently of the standby, and Backoffice depends only on the standby for data.
