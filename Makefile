PROTOC ?= protoc
PROTO_FILE := proto/sum.proto

.PHONY: proto build server client test

# Regenerate Go code from proto/sum.proto (requires protoc, protoc-gen-go and
# protoc-gen-go-grpc on PATH).
proto:
	$(PROTOC) --go_out=. --go_opt=module=example.com/service-a \
		--go-grpc_out=. --go-grpc_opt=module=example.com/service-a $(PROTO_FILE)

build:
	go build ./...

server:
	go run ./cmd/server

client:
	go run ./cmd/client $(ARGS)

test:
	go test ./...
