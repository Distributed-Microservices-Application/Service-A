# Service-A

A minimal gRPC service in Go: the client sends two integers and the server
returns their sum. Requires Go 1.26+ (see `go.mod`).

## Layout

```
proto/sum.proto        service definition (Calculator.Add)
gen/sum/               generated Go protobuf / gRPC code
internal/server/       server implementation (+ unit tests)
cmd/server/            server binary
cmd/client/            client binary
Dockerfile             multi-stage image that builds and runs the server
.dockerignore          files excluded from the Docker build context
```

## Run locally

```bash
go run ./cmd/server                 # listens on :50051
go run ./cmd/client 5 7             # prints: 5 + 7 = 12
```

The client accepts `-addr` (default `localhost:50051`) and `-timeout`
(default `5s`). Use `--` before negative numbers so they are not parsed as
flags: `go run ./cmd/client -- -3 10` prints `-3 + 10 = 7`.

## Run with Docker

Build the image:

```bash
docker build -t service-a:latest .
```

Run the server container:

```bash
docker run --rm -p 50051:50051 service-a:latest
```

Then call it from another terminal:

```bash
go run ./cmd/client -addr localhost:50051 5 7
# 5 + 7 = 12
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
