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

# Build the server binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/server ./cmd/server

# Runtime stage
FROM gcr.io/distroless/static-debian12

WORKDIR /

COPY --from=builder /out/server /server

EXPOSE 50051

ENTRYPOINT ["/server"]
CMD ["-addr", ":50051"]
