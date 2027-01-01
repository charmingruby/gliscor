# Phase 3A — CDC and Projector

The [Debezium connector](../infra/debezium/ledger.json) reads the Ledger primary’s WAL through `pgoutput` and publishes records to Kafka. It uses the `gliscor_ledger` logical slot and publication. Kafka Connect keeps the source offsets in its existing offsets topic. [Debezium PostgreSQL connector](https://debezium.io/documentation/reference/3.3/connectors/postgresql.html)

| Topic | Contents |
| --- | --- |
| `ledger.public.transactions` | Financial transaction headers |
| `ledger.public.posting` | Debit and credit postings |

## Run locally

1. Run `task compose`. It starts the infrastructure, applies the Ledger migrations, checks standby replay, initializes the MongoDB replica set, and registers the connector for the two topics. Migration 999999 inserts the demo accounts and records a balanced opening transaction for Alice. Check the connector task in [Kafka UI](http://localhost:8080).
2. Run `task projector` to start `projector consume`. The worker runs one Erebor listener per topic with the `gliscor-projector` group by default. Keep the default `directConnection=true&replicaSet=rs0` in the MongoDB host URI.

On first startup, the connector snapshots `transactions` and `posting`, then streams committed changes. Running `task compose` again also applies connector configuration changes. Use a fresh lab stack if the existing volumes were initialized with direct fixture balances or experimental baseline data. The opening transaction is part of the fresh migration history.

## Verify the flow

Inspect the seeded opening in [Kafka UI](http://localhost:8080). Its header and two postings have `op=r` from the initial snapshot. Start the Ledger with `task ledger` and post a transfer while the connector is running. The new transfer has `op=c`. Use a new Hurl idempotency key for each transfer.

Match `after.id` on the header to `after.transaction_id` on the postings. For each movement, the Projector waits for the header and both postings, checks that they balance, and applies them when both account sequences are contiguous.

The Projector starts each account at zero and applies postings from sequence one. Accounts appear in the projection when their first posting arrives. It stores incoming records in MongoDB before acknowledging Kafka. It publishes the two statement entries and advances both balances in one MongoDB transaction once the complete movement is present and both account sequences are contiguous. Restarting the worker drains ready pending movements and resumes the consumer group. [MongoDB Go driver transactions](https://www.mongodb.com/docs/drivers/go/current/crud/transactions/)

## Inspect and recover

Open [Mongo Express](http://localhost:8081/db/query) after starting the stack and initializing the MongoDB replica set. After the Projector processes a transfer, open `balances` to see the updated balances and `postings` to see the debit and credit entries.

| Collection in `query` | What to inspect |
| --- | --- |
| `balances` | Current balances, `applied_seq`, `observed_seq`, `as_of` and `gap_since` when a predecessor is missing |
| `postings` | The applied entries, keyed by posting ID and indexed by tenant, account and sequence |
| `pending_transactions` | Buffered movement fragments, first observation time and applied marker |

Check consumer lag by topic in [Kafka UI](http://localhost:8080). Kafka stores the committed offsets for the Projector group.

A gap leaves the balances at their last contiguous sequences. When the missing records arrive, the worker can apply the buffered movements. To replay records still retained in Kafka, temporarily run the Projector with a fresh consumer group. Replay writes to the same MongoDB collections and applied movements are deduplicated.

```sh
KAFKA_GROUP_ID=gliscor-projector-replay-1 task projector
```

Use a new group name for a fresh replay. Stop the replay worker after it catches up and restart the usual group. A gap whose required events have expired remains visible in MongoDB for reconstruction from durable history in phase 4.
