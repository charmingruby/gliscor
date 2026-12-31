# Phase 3A — Financial CDC

The Ledger commits transactions and postings to the PostgreSQL primary. The [Debezium connector](../infra/debezium/ledger.json) reads the primary’s WAL through `pgoutput` and publishes records to Kafka. It creates the `gliscor_ledger` publication for `transactions` and `posting` and uses a logical replication slot of the same name. Kafka Connect stores source offsets in its existing Kafka offsets topic.

| Topic | Contents |
| --- | --- |
| `ledger.public.transactions` | Financial transaction headers |
| `ledger.public.posting` | Debit and credit postings |
| `ledger.transaction` | Boundaries and event counts for streamed transactions |

## Run locally

1. Start the infrastructure with `task compose` and apply the Ledger migrations with `task mig:up DB_NAME=ledger DB_PORT=55432`.
2. Run `task ledger` and send the [transfer request](../api/ledger/post-transaction-v1.hurl). Keep the returned transaction ID to check the initial snapshot.
3. Run `task cdc:register` once PostgreSQL and Kafka Connect are ready. Check the connector and its task with `task cdc:status`.
4. Open Kafka UI at `http://localhost:8080`. Look for the transaction ID in the header and both postings with `op=r`.
5. Send another transfer with a new idempotency key. Check for the new header and both postings with `op=c`. Match the header’s `after.id` to each posting’s `after.transaction_id`.

For a streamed transfer, the `END` event reports one header and two postings. To inspect them together, compare the records’ PostgreSQL `source.txId` with the portion before `:` in the `END` ID. The LSN suffix can differ between records from the same commit.

`snapshot.mode=initial` loads existing rows on first startup, when the connector has no stored offsets. Later starts resume from the stored source position. Snapshot records carry the source rows, while transaction boundary metadata applies to streamed changes. [Debezium PostgreSQL connector](https://debezium.io/documentation/reference/3.3/connectors/postgresql.html)

The next slice builds the Projector’s MongoDB materialization. Balance initialization needs an explicit baseline for the lab accounts because their starting balances come from fixtures in `accounts`.
