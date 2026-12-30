# Phase 1A

Run the Go processes locally and start their infrastructure with `task compose`. Once PostgreSQL is accepting connections, apply Ledger migrations with `task mig:up DB_NAME=ledger DB_PORT=55432`.

| Task | Process | Local dependency |
| --- | --- | --- |
| `task ledger` | Financial posting API, HTTP on 4000 | PostgreSQL primary on 55432 |
| `task query` | Public query API foundation, HTTP on 4001 | MongoDB on 27017 |
| `task backoffice` | Operational API, HTTP on 4002 | PostgreSQL standby on 55433 |
| `task projector` | Worker foundation with its own MongoDB connection | MongoDB on 27017 |

Ledger and Backoffice each load `DATABASE_URL` from their own command environment. Projector and Query each load `MONGODB_URI`. Copy the relevant `.env.example` to `.env` in its `cmd/` directory for local overrides. Each process also has a `:watch` task. `task build` produces the four service binaries and is the CI entry point.

Ledger and Query check their database on `/readyz`. Projector is a worker and reports a successful MongoDB connection in its startup log.

The standby takes its initial base backup from `ledger-db` into its own volume and then streams WAL asynchronously. Apply migrations to the primary. Start Backoffice once the standby is accepting connections. Backoffice uses the existing PostgreSQL credentials and `postgrex.Connect`, as Ledger does. Keep `target_session_attrs=standby` in your Backoffice `DATABASE_URL` when overriding its default. The Backoffice readiness probe checks replica freshness on each request. See [Phase 1C](phase-1c.md) for the read contract.

Kafka, Connect and Kafka UI remain available for financial CDC in phase 3A. Configure the financial connector in that phase. The Projector rebuild mode enters in phase 4.

## Phase 1B decisions

- Provision one opening counterparty account per tenant and asset with zero initial balance. A Ledger-controlled opening use case debits that account and credits the customer account in the same commit. Only openings can take the designated counterparty negative. Transfers use ordinary accounts and enforce available funds. The public Kong route in 1B accepts transfers.
- Hash a typed, canonical command with its type, normalized account IDs and asset, integer amount, and optional business reference. Scope the persisted result by tenant, client, and key. Retain successful results and definitive refusals throughout the lab phase, with no expiry task. Leave the production retention window and business-reference policy for the public contract.
- Start a serializable PostgreSQL transaction for each financial attempt. Retry the entire attempt with bounded jitter on serialization failures, keeping the same operation IDs. Return an uncertain outcome when commit confirmation is lost and let the caller replay with the same key. Check balances against the journal in an independent verifier.
