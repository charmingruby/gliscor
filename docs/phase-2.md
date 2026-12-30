# Phase 2 — Financial rules

Ledger accepts transfers, adjustments, and reversals at `POST /transactions` through Kong on port 8000. Each successful operation commits two postings, the balances and sequences, and the idempotency outcome in one transaction.

| Command | Inputs | Rule |
| --- | --- | --- |
| `transfer` | Source, destination, asset, amount | A configured daily limit caps outgoing transfers from the source account. |
| `adjustment` | Source, destination, asset, amount | One account is the tenant’s designated counterparty for the asset. Use it as source to credit a customer and as destination to debit a customer. |
| `reversal` | Original transaction ID, amount | Ledger derives the accounts and asset from the original transfer and posts in the opposite direction. Reverse the remaining amount for a full reversal or a smaller amount for a partial reversal. |

Adjustments and reversals require sufficient funds when debiting a customer account. Reversals consume the amount remaining on the original transfer. Ledger records the original ID on the new journal entry.

A limit applies from midnight UTC to the next midnight. Its usage comes from confirmed outgoing transfers in that window. Incoming transfers, adjustments, and reversals leave that usage unchanged. Set `accounts.daily_debit_limit_minor` in the primary to configure a lab account. A null value is unlimited and zero blocks outgoing transfers.

```sql
UPDATE accounts SET daily_debit_limit_minor = 5000
WHERE tenant_id = 'demo' AND id = 'demo-alice';
```

Financial refusals return HTTP 422 with a stable code, including `daily_debit_limit_exceeded`, `original_transfer_not_found`, `reversal_exceeds_original`, and `insufficient_funds`. Replay the same request and idempotency key to retrieve its original outcome.

## Run locally

Apply the Ledger migrations to a fresh lab database before starting Ledger and Backoffice with the [local stack](../README.md). The phase 2 schema is defined in the initial migrations, so an existing lab database needs a reset or a separate schema upgrade. Use the [adjustment request](../api/ledger/post-adjustment-v1.hurl) with the demo accounts. For the [reversal request](../api/ledger/post-reversal-v1.hurl), first [post a transfer](../api/ledger/post-transaction-v1.hurl) and copy its transaction ID into the file.
