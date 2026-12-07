# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Install build dependencies (git may be needed for some modules)
RUN apk add --no-cache git

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build the server and client binaries
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/server ./cmd/server && \
    CGO_ENABLED=0 GOOS=linux go build -o /out/client ./cmd/client

# Client image: run with `docker run <image> -addr service-a:50051 5 7`
FROM gcr.io/distroless/static-debian12 AS client

WORKDIR /

COPY --from=builder /out/client /client

ENTRYPOINT ["/client"]

# Runtime stage (default target)
FROM gcr.io/distroless/static-debian12 AS server

WORKDIR /

COPY --from=builder /out/server /server

EXPOSE 50051

ENTRYPOINT ["/server"]
CMD ["-addr", ":50051"]
