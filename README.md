# Service-A

Go gRPC service (`sum.Calculator/Add`). It receives two integers, returns their sum, stores the result in a PostgreSQL outbox, and a background worker publishes pending rows to Kafka every 3 seconds.

## Run

**With full stack (recommended):** see [`../Docker-Compose/README.md`](../Docker-Compose/README.md).

**Local:**
```bash
go run ./cmd/server
go run ./cmd/client 5 7   # 5 + 7 = 12 (use -- before negative numbers)
```

## Config

| Env / Flag | Default | Purpose |
|---|---|---|
| `LISTEN_ADDR` / `-addr` | `:50051` | gRPC listen address |
| `METRICS_ADDR` / `-metrics-addr` | `:9101` | Metrics/health (`/metrics`, `/healthz`) |
| `DATABASE_URL` / `-database-url` | `postgres://postgres:postgres@localhost:5432/service_a?sslmode=disable` | Outbox DB |
| `KAFKA_BROKERS` / `-kafka-brokers` | `localhost:9092` | Kafka brokers |
| `KAFKA_TOPIC` / `-kafka-topic` | `service-a.sums` | Kafka topic |

## k6 test

```bash
cd Service-A
k6 run service-a.k6.js
# options: -e GRPC_ADDR=localhost:50051 -e VUS=10 -e DURATION=1m
```
