# Gliscor

A double-entry ledger with Ledger, Backoffice, Projector, and Query processes built on Lab.

## Getting Started

Install Go, Task, Docker Compose, and [golang-migrate](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate) with PostgreSQL support.

```sh
task compose
```

This starts the infrastructure, applies Ledger migrations, checks standby replay, initializes MongoDB, and registers the Debezium connector. Start the Ledger on the host.

```sh
task ledger
```

Run `task backoffice`, `task projector`, and `task query` in separate terminals.

## API

Install Hurl and run the [posting request](api/ledger/post-transaction-v1.hurl) after starting the Ledger and Kong. Edit the variables and payload inside the file as needed.

```sh
hurl api/ledger/post-transaction-v1.hurl
```

The [Backoffice Hurl calls](api/backoffice) use the private Kong proxy at `http://localhost:8001`. The transaction detail call needs an ID from a posted transaction.

The [Query Hurl calls](api/query) use the public Kong proxy on port 8000. Run the Projector and Query, then use the demo account `demo-alice` to read the opening balance and statement.

## Docs

- [Local topology and phase 1B decisions](docs/phase-1a.md)
- [Lab documentation](https://github.com/charmingruby/qwer/blob/main/docs/lab/README.md)
- [Financial posting](docs/phase-1b.md)
- [Backoffice operational reads](docs/phase-1c.md)
- [Financial rules](docs/phase-2.md)
- [Financial CDC](docs/phase-3a.md)
- [Balance and statement queries](docs/phase-3b.md)
