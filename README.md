# Service-A

A minimal gRPC service in Go. The client sends two integers, Service-A returns
their sum **and forwards that sum to Service-B**, which adds it to a running
total stored in PostgreSQL. Requires Go 1.26+ (see `go.mod`).

```
client ──gRPC──▶ Service-A ──HTTP POST /add──▶ Service-B
```

## Layout

```
proto/sum.proto        service definition (Calculator.Add)
gen/sum/               generated Go protobuf / gRPC code
internal/server/       server implementation (+ unit tests)
internal/serviceb/     HTTP client that forwards sums to Service-B
cmd/server/            server binary
cmd/client/            client binary
Dockerfile             multi-stage image with `server` (default) and `client` targets
.dockerignore          files excluded from the Docker build context
```

## Run with Docker Compose

The complete stack (Service-A + Service-B + PostgreSQL) lives in the sibling
`Docker-Compose` directory:

```bash
cd ../Docker-Compose
docker compose up --build -d
docker compose run --rm client 5 7     # 5 + 7 = 12
curl localhost:3000/sum                # {"total":12}
```

See [`../Docker-Compose/README.md`](../Docker-Compose/README.md) for details.

## Run locally

Start Service-B (and its PostgreSQL) first, or point `SERVICE_B_URL` at a
running instance. Then:

```bash
go run ./cmd/server                 # listens on :50051
go run ./cmd/client 5 7             # prints: 5 + 7 = 12
```

Service-A returns an error to the gRPC caller if Service-B cannot be reached,
so a successful response means the sum was stored.

Configuration:

| Flag             | Environment      | Default                  |
| ---------------- | ---------------- | ------------------------ |
| `-addr`          | `LISTEN_ADDR`    | `:50051`                 |
| `-service-b-url` | `SERVICE_B_URL`  | `http://localhost:3000`  |

The client accepts `-addr` (default `localhost:50051`, or `SERVICE_A_ADDR` when
set) and `-timeout` (default `5s`). Use `--` before negative numbers so they are
not parsed as flags: `go run ./cmd/client -- -3 10` prints `-3 + 10 = 7`.

## Run with Docker

Build the server image (the default target):

```bash
docker build -t service-a:latest .
```

Run the server container, pointing it at Service-B:

```bash
docker run --rm -p 50051:50051 \
  -e SERVICE_B_URL=http://host.docker.internal:3000 \
  service-a:latest
```

Build and run the client image instead with `--target client`:

```bash
docker build -t service-a-client:latest --target client .
docker run --rm --network host service-a-client 5 7
```

If port `50051` is already in use on your host, map a different host port:

```bash
docker run --rm -p 50052:50051 service-a:latest
go run ./cmd/client -addr localhost:50052 5 7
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
