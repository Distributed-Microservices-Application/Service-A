# Service-A

Go gRPC service that receives two integers, returns their sum, and durably queues the result for downstream processing using the **transactional outbox pattern**.

- **gRPC API**: `sum.Calculator/Add` (see `proto/sum.proto`)
- **Storage**: writes each computed sum to a PostgreSQL outbox table
- **Publisher**: a background worker polls pending outbox rows every **3 seconds** and publishes them to Kafka
- **Metrics**: Prometheus metrics + health endpoint on a separate HTTP port (`:9101`)

```
client ──gRPC──▶ Service-A ──(outbox DB)──▶ outbox worker ──Kafka(topic: service-a.sums)──▶ Service-B ──▶ PostgreSQL
```

## Layout

```text
proto/sum.proto          service definition (Calculator.Add)
gen/sum/                 generated Go protobuf / gRPC code
internal/server/         gRPC server implementation (+ unit tests)
internal/outbox/         outbox store + worker (polls every 3s)
internal/kafkaproducer/  Kafka publisher used by the outbox worker
internal/metrics/        Prometheus metrics
cmd/server/              server binary
cmd/client/              client binary
service-a.k6.js          k6 gRPC load/smoke test
Dockerfile               multi-stage image with `server` (default) and `client` targets
```

## Run with Docker Compose

The complete stack (Service-A + outbox DB + Kafka + Service-B + PostgreSQL + monitoring) lives in `../Docker-Compose`:

```bash
cd ../Docker-Compose
docker compose up --build -d
docker compose run --rm client 5 7     # 5 + 7 = 12 (stored in outbox)
sleep 5                                # wait for outbox worker (3s poll) + consumer
curl http://localhost:3000/sum         # {"total":12}
```

See [`../Docker-Compose/README.md`](../Docker-Compose/README.md) for details.

## Run locally

Start PostgreSQL (for the Service-A outbox) and Kafka first. Then:

```bash
go run ./cmd/server                 # listens on :50051, writes outbox, worker publishes to Kafka
go run ./cmd/client 5 7             # prints: 5 + 7 = 12
```

Service-A returns an error to the gRPC caller if the sum cannot be written to the outbox DB. Publishing to Kafka happens asynchronously via the outbox worker (every 3 seconds), so a successful gRPC response means the sum was durably queued for delivery.

### Configuration

| Flag / Env | Default | Purpose |
|---|---|---|
| `-addr` / `LISTEN_ADDR` | `:50051` | gRPC listen address |
| `-metrics-addr` / `METRICS_ADDR` | `:9101` | Prometheus metrics / health HTTP server |
| `-database-url` / `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/service_a?sslmode=disable` | Outbox PostgreSQL connection |
| `-kafka-brokers` / `KAFKA_BROKERS` | `localhost:9092` | Comma-separated Kafka brokers |
| `-kafka-topic` / `KAFKA_TOPIC` | `service-a.sums` | Kafka topic for sum events |

The client accepts `-addr` (default `localhost:50051`, or `SERVICE_A_ADDR` when set) and `-timeout` (default `5s`). Use `--` before negative numbers:

```bash
go run ./cmd/client -- -3 10   # -3 + 10 = 7
```

## Run with Docker

Build the server image (default target):

```bash
docker build -t service-a:latest .
```

Run the server container:

```bash
docker run --rm -p 50051:50051 -p 9101:9101 \
  -e DATABASE_URL=postgres://postgres:postgres@host.docker.internal:5432/service_a?sslmode=disable \
  -e KAFKA_BROKERS=host.docker.internal:9092 \
  -e KAFKA_TOPIC=service-a.sums \
  service-a:latest
```

Build and run the client image:

```bash
docker build -t service-a-client:latest --target client .
docker run --rm --network host service-a-client 5 7
```

## k6 load test

A k6 gRPC script is provided at `service-a.k6.js` (tests `sum.Calculator/Add`).

```bash
# from Service-A/
k6 run service-a.k6.js

# custom load
k6 run -e GRPC_ADDR=localhost:50051 -e VUS=10 -e DURATION=1m service-a.k6.js
```

Variables: `GRPC_ADDR` (default `localhost:50051`), `VUS` (default `1`), `DURATION` (default `30s`), `SLEEP` (default `1`s). Run the command from the `Service-A/` directory so the proto path (`./proto/sum.proto`) resolves.

## Regenerate protobuf code

Generated code is committed. Only needed if `proto/sum.proto` changes:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
make proto
```

## Test

```bash
go test ./...
```
