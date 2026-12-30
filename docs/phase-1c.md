# Phase 1C — Backoffice reads

Backoffice serves operational reads from the Ledger PostgreSQL standby. Ledger writes to the primary, which streams WAL to the standby asynchronously. Run both Go processes on the host. The standby receives Ledger migrations through replication. Backoffice reads from the standby with SELECT statements and has its own connection pool, capped at eight connections.

The [Kong configuration](../infra/kong/kong.yaml) serves Ledger on port 8000 and forwards the `/backoffice/` prefix on loopback port 8001 with the original path. Backoffice handles route and method matching. Backoffice binds to loopback on port 4002 by default. If a Docker host cannot route from a container to host loopback, set Backoffice's `BIND_ADDRESS` to the private address reachable by that Docker host. Keep the listener private while authentication is pending.

## Run locally

Start only the infrastructure used by this phase, then migrate the primary.

```sh
docker compose up -d ledger-db ledger-read-db kong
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

Every request requires `X-Tenant-ID`. The list accepts `account_id`, `type` (`transfer` or `opening`), RFC3339 `from` (inclusive) and `to` (exclusive), and `limit` (default 25, range 1–100). Pass `next_cursor` as `cursor` with the same tenant and filters to continue. The cursor carries the last transaction’s confirmation time and ID. Transactions with equal confirmation times are ordered by ID. Filters with no matching transactions return an empty page. Detail and account reads return the resource directly and return 404 when it is absent from the tenant's available data.

The direct `/readyz` probe checks database connectivity. Query failures use the standard internal error response. Because WAL replay is asynchronous, recent commits may take time to appear in Backoffice. Monitor replay lag in PostgreSQL. Ledger commits independently of the standby.
