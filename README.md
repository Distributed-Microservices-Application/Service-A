# Service-A

A minimal gRPC service in Go. The client sends two integers, Service-A returns
their sum and stores it in a PostgreSQL **outbox table**. A background worker
polls pending outbox rows every **3 seconds** and publishes them to Kafka.
Service-B consumes the Kafka messages and adds them to a running total stored in
PostgreSQL. Requires Go 1.26+ (see `go.mod`).

```
client ──gRPC──▶ Service-A ──(outbox DB)──▶ outbox worker ──Kafka(topic: service-a.sums)──▶ Service-B ──▶ PostgreSQL
```

## Layout

```
proto/sum.proto        service definition (Calculator.Add)
gen/sum/               generated Go protobuf / gRPC code
internal/server/       gRPC server implementation (+ unit tests)
internal/outbox/       outbox store + worker (polls every 3s)
internal/kafkaproducer Kafka publisher used by the outbox worker
cmd/server/            server binary
cmd/client/            client binary
Dockerfile             multi-stage image with `server` (default) and `client` targets
.dockerignore          files excluded from the Docker build context
```

## Run with Docker Compose

The complete stack (Service-A + outbox DB + Kafka + Service-B + PostgreSQL)
lives in the sibling `Docker-Compose` directory:

```bash
cd ../Docker-Compose
docker compose up --build -d
docker compose run --rm client 5 7     # 5 + 7 = 12 (stored in outbox)
sleep 5                                # wait for outbox worker (3s poll) + consumer
curl localhost:3000/sum                # {"total":12}
```

See [`../Docker-Compose/README.md`](../Docker-Compose/README.md) for details.

## Run locally

Start PostgreSQL (for Service-A outbox) and Kafka first. Then:

```bash
go run ./cmd/server                 # listens on :50051, writes outbox, worker publishes to Kafka
go run ./cmd/client 5 7             # prints: 5 + 7 = 12
```

Service-A returns an error to the gRPC caller if the sum cannot be written to
the outbox DB. Publishing to Kafka happens asynchronously via the outbox worker
(every 3 seconds), so a successful gRPC response means the sum was durably
queued for delivery.

Configuration:

| Flag             | Environment      | Default                                                        |
| ---------------- | ---------------- | -------------------------------------------------------------- |
| `-addr`          | `LISTEN_ADDR`    | `:50051`                                                       |
| `-database-url`  | `DATABASE_URL`   | `postgres://postgres:postgres@localhost:5432/service_a?sslmode=disable` |
| `-kafka-brokers` | `KAFKA_BROKERS`  | `localhost:9092`                                               |
| `-kafka-topic`   | `KAFKA_TOPIC`    | `service-a.sums`                                               |

The client accepts `-addr` (default `localhost:50051`, or `SERVICE_A_ADDR` when
set) and `-timeout` (default `5s`). Use `--` before negative numbers so they are
not parsed as flags: `go run ./cmd/client -- -3 10` prints `-3 + 10 = 7`.

## Run with Docker

Build the server image (the default target):

```bash
docker build -t service-a:latest .
```

Run the server container, pointing it at the outbox DB and Kafka:

```bash
docker run --rm -p 50051:50051 \
  -e DATABASE_URL=postgres://postgres:postgres@host.docker.internal:5432/service_a?sslmode=disable \
  -e KAFKA_BROKERS=host.docker.internal:9092 \
  -e KAFKA_TOPIC=service-a.sums \
  service-a:latest
```

Build and run the client image instead with `--target client`:

```bash
docker build -t service-a-client:latest --target client .
docker run --rm --network host service-a-client 5 7
```

## Regenerate the protobuf code

The generated code is committed, so protoc is only needed if you change
`proto/sum.proto`:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
make proto
```

## Test

```bash
go test ./...
```
