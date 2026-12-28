# Phase 0 development and operations guide

Phase 0 establishes the local infrastructure and service boundaries. The Ledger and Projector run as Go processes on the host. Docker Compose runs PostgreSQL, MongoDB, Kafka, Kafka Connect with Debezium, and Kafka UI.

The Ledger runs the Lab ticket module against one PostgreSQL primary. Projector connects to MongoDB at startup and exposes health endpoints. The synthetic CDC flow delivers inserts to Kafka. Financial posting, Projector projections, and the gateway are later deliveries.

## How the components communicate

```mermaid
flowchart LR
    L["Ledger · localhost:4000"] -->|"SQL via localhost:55432"| PG["PostgreSQL · ledger-db:5432"]
    Q["Projector · localhost:4001"] -->|"MongoDB via localhost:27017"| M["MongoDB · projector-db:27017"]
    PG -->|"Logical WAL via pgoutput"| D["Debezium · connect:8083"]
    D -->|"CDC events"| K["Kafka · kafka:29092"]
    B["Browser · localhost:8080"] --> U["Kafka UI"]
    U --> K
    U --> D
```

Containers resolve service names on the Compose network. Host processes use the published loopback ports. Kafka advertises `kafka:29092` to containers and `localhost:9092` to host clients. Kafka UI uses the internal broker and Connect addresses.

The Ledger uses one PostgreSQL connection pool for the ticket module. PostgreSQL runs with logical WAL enabled so Debezium can capture changes. Projector uses its own MongoDB connection and checks it during startup.

## Start and inspect the local stack

Install Go, Task, Docker Compose, and the PostgreSQL build of `golang-migrate`. Run the following commands from the repository root.

```sh
task compose
task mig:up DB_NAME=ledger DB_PORT=55432
task ledger
```

Start Projector in a second terminal with `task projector`. Check the readiness endpoint of each process.

```sh
curl -fsS http://localhost:4000/readyz
curl -fsS http://localhost:4001/readyz
```

`task mig:up` uses `DB_NAME` for both the PostgreSQL database name and the migration directory `db/<name>/migration/`. `DB_PORT` is the port published on the host.

The services have local defaults. Put optional environment files in `cmd/ledger/.env` and `cmd/projector/.env`. Task runs each service from its command directory. See the [Ledger environment example](../cmd/ledger/.env.example) and [Projector environment example](../cmd/projector/.env.example) for `DATABASE_WRITE_URL` and `MONGODB_URI`. Use `task ledger:watch` and `task projector:watch` for optional Air hot reload.

### Reproduce CDC

1. Apply the Ledger migrations. They create the ticket table, the synthetic `public.cdc_probe` table, and the `ledger_cdc` publication for inserts on the probe table.
2. Open [Kafka UI](http://localhost:8080), choose **gliscor → Kafka Connect → ledger**, and create the `ledger` connector using [ledger.json](../infra/cdc/ledger.json).
3. Once the connector and its task show **RUNNING**, insert a synthetic row.

```sh
docker compose exec -T ledger-db psql -X -v ON_ERROR_STOP=1 -U postgres -d ledger \
  -c 'INSERT INTO public.cdc_probe (id) VALUES (gen_random_uuid()::text) RETURNING id'
```

4. Open **Topics → ledger.public.cdc_probe → Messages**. The create event has `op: "c"` and the returned ID in `after.id`.

The connector uses `snapshot.mode=no_data`. Insert the probe after capture is active. The PostgreSQL volume keeps the logical slot, and Kafka stores messages and the Kafka Connect configuration, status, and offsets.

## Maintain the project

| Area | Location |
| --- | --- |
| Startup, migrations, build, and lint commands | [Taskfile.yml](../Taskfile.yml) |
| Infrastructure images, ports, and volumes | [docker-compose.yml](../docker-compose.yml) |
| Service wiring and environment configuration | [Ledger startup](../cmd/ledger/main.go), [Ledger config](../config/ledger.go), [Projector startup](../cmd/projector/main.go), [Projector config](../config/projector.go) |
| Lab reference for endpoints, use cases, and repositories | [Ticket module](../internal/ticket) |
| Ledger schema and CDC publication | [Ledger migrations](../db/ledger/migration) |
| Source database, replication slot, and table filters for CDC | [Debezium configuration](../infra/cdc/ledger.json) |
| Continuous integration | [Build workflow](../.github/workflows/ci.yml) |

Use numbered SQL migrations for schema changes and run `task mig:up DB_NAME=ledger DB_PORT=55432`. For changes to captured tables, review the publication and connector filters together. Run `task build` and `task lint` locally. The build produces `bin/ledger` and `bin/projector` from the root Go module. CI runs the build, and the existing integration tests use disposable PostgreSQL containers through Testcontainers.

```sh
env -u TEST_DATABASE_URL go test -p 1 -race ./...
```

| Symptom | First check |
| --- | --- |
| An API exits during startup | Read the Go process logs, check its database URL, and run `docker compose ps`. |
| Kafka Connect is unavailable in the UI | Inspect `docker compose logs --tail=100 connect kafka`. Connect can still be starting after the databases are healthy. |
| Connector registration fails | Check that the Ledger migrations created `ledger_cdc`, then check the connector task details in Kafka UI. |
| The CDC topic has no events | Confirm the task is running, insert a new probe row, and check the Connect logs. |

Stop the Go processes, then use `docker compose down --remove-orphans` to stop the infrastructure while preserving data volumes. Use the same command before restarting a stack that ran the previous MongoDB service name. The Projector reuses the `query-mongo-data` volume and the existing MongoDB database name.

## Phase 0 validation

A disposable Compose project started from fresh volumes. Both migrations applied, the host APIs answered `/readyz`, and the Ledger created and read a ticket through the single primary. Kafka received the committed CDC probe and the preceding rolled-back probe was absent. Build, lint, and local Go tests passed.

A local sample of 100 sequential serializable transactions with one synthetic insert each measured `COMMIT` round-trip latency from `psql` inside the primary container. With local synchronous commit and CDC active, p50 was **0.926 ms**, p95 **1.409 ms**, and p99 **2.874 ms**.
