# Phase 3B — Query API

The Query process reads the Projector's `balances` and `postings` collections in MongoDB. Ledger remains the source of the journal. The Query repositories use read operations only. The loopback lab MongoDB runs without authentication. On an authenticated deployment, set the Query process's `MONGODB_URI` to a MongoDB account with the `read` role on the `query` database.

## Endpoints

Both requests use the public Kong proxy on port 8000 and require `X-Tenant-ID`. Kong forwards `GET /accounts/…` to Query, which matches the balance and statement paths.

| Endpoint | Response |
| --- | --- |
| `GET /accounts/{account_id}/balance` | Asset, posted and available balances in minor units, applied sequence, timestamp of the last applied posting and its age in milliseconds |
| `GET /accounts/{account_id}/statement` | Applied postings in descending account sequence and `next_cursor` when more entries are available |

`freshness_ms` is the age of `as_of`. An idle account can have an old timestamp while fully caught up. Use `min_seq` to confirm that a balance includes a specific posting. Pass the account's sequence from the Ledger's `account_versions` response. Query waits for up to 500 ms and returns `503` with `{"code":"projection_not_ready"}` if it cannot reach that sequence in time. An account with no applied postings returns `404` on a balance request without a positive `min_seq`.

The statement accepts `limit` from 1 to 100 (default 25), an inclusive RFC3339 `from`, an exclusive RFC3339 `to`, and an opaque `cursor`. Use the same tenant, account and date filters on subsequent pages. The cursor keeps the first page's upper sequence and the exclusive position of the next page. New postings appear in a new statement traversal. An empty statement returns `postings: []`.

## Verify locally

Run `task compose`, then start `task ledger`, `task projector` and `task query` in separate terminals.

```sh
hurl api/query/get-balance-v1.hurl
hurl api/ledger/post-transaction-v1.hurl
hurl api/query/get-statement-v1.hurl
```

In a fresh lab, Alice's opening balance is 10000 minor units at sequence 1. The first demo transfer lowers it to 9000 at sequence 2. Set `min_seq` in the balance Hurl file to the sequence returned by the Ledger for Alice. The statement includes the transfer and the opening posting.

To verify pagination, set `limit` to 1 and pass the returned `next_cursor` as the `cursor` query parameter on the next request. To verify freshness, pause the Projector, send a transfer with a fresh idempotency key and request the new `min_seq`. The request returns `503`, while a request without `min_seq` can still return the last projected balance. Restart the Projector and retry the same query.
