# Gliscor

A double-entry ledger with independent Ledger and Projector services built on Lab.

## Getting Started

Install Go, Task, Docker Compose, and [golang-migrate](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate) with PostgreSQL support.

```sh
task compose
task mig:up DB_NAME=ledger DB_PORT=55432
task ledger
```

Run `task projector` in another terminal.

## Docs

- [Phase 0 operations guide](docs/phase-0.md)
- [Lab documentation](https://github.com/charmingruby/qwer/blob/main/docs/lab/README.md)
