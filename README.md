# Gliscor

Gliscor is a double-entry ledger project. Ledger and Query are independent Go services based on Lab.

See the [Phase 0 development and operations guide](docs/phase-0.md) for architecture, local setup, and troubleshooting.

| Service | Module                     | HTTP             | Database                                     |
| ------- | -------------------------- | ---------------- | -------------------------------------------- |
| Ledger  | [apps/ledger](apps/ledger) | `localhost:4000` | PostgreSQL on `localhost:55432`              |
| Query   | [apps/query](apps/query)   | `localhost:4001` | MongoDB on `localhost:27017` for projections |

## Local development

Install Go, Task, the PostgreSQL build of [golang-migrate](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate), and Docker Compose. Run the startup tasks from the repository root.

```sh
task compose
task mig:up
task ledger
```

In a second terminal, run `task query`. The APIs expose `/readyz`. Use `task ledger:watch` and `task query:watch` for hot reload with Air.

`task compose` starts the local infrastructure. Ledger uses one PostgreSQL instance for its database operations. Configure Ledger with `DATABASE_WRITE_URL` and Query with `MONGODB_URI`. MongoDB creates the projection database on its first write. `task mig:up` applies the Ledger SQL migrations.

Kafka is available at `localhost:9092`. Open [Kafka UI](http://localhost:8080) to browse topics, messages, consumer groups, and connectors. `docker compose down --remove-orphans` stops the infrastructure and preserves its volumes.

## Inspect Ledger CDC

The `connect` service in [docker-compose.yml](docker-compose.yml) runs Kafka Connect with the Debezium plugin. Its `BOOTSTRAP_SERVERS` points to the Kafka broker at `kafka:29092`. The connector settings in [ledger.json](infra/cdc/ledger.json) point to the Ledger primary at `ledger-db:5432` and select the `ledger_cdc` publication created by `task mig:up`. Both addresses are on the Compose network.

After running `task compose` and `task mig:up`, open [Kafka UI](http://localhost:8080), select the `gliscor` cluster, and open Kafka Connect. In the `ledger` Connect instance, create a connector named `ledger` using the settings in `infra/cdc/ledger.json`. Once the connector is running, insert a row in the Ledger primary using a SQL client.

```sql
INSERT INTO public.cdc_probe (id) VALUES (gen_random_uuid()::text);
```

Open the `ledger.public.cdc_probe` topic in Kafka UI to see the Debezium event.

## Checks

CI runs `task build` for both services. Run `task lint` locally to format and lint. The Lab integration tests use disposable PostgreSQL containers through Testcontainers.

```sh
go -C apps/ledger test -p 1 -race ./...
go -C apps/query test -race ./...
```

[Lab guides](https://github.com/charmingruby/qwer/tree/main/docs/lab) · [Debezium PostgreSQL connector](https://debezium.io/documentation/reference/3.3/connectors/postgresql.html) · [MongoDB Go driver](https://www.mongodb.com/docs/drivers/go/current/connect/mongoclient/)
