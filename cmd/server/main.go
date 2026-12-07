package main

import (
	"flag"
	"log"
	"net"
	"os"

	"example.com/service-a/gen/sum"
	serversvc "example.com/service-a/internal/server"
	"example.com/service-a/internal/serviceb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	addr := flag.String("addr", envOr("LISTEN_ADDR", ":50051"), "address to listen on")
	serviceBURL := flag.String("service-b-url", envOr("SERVICE_B_URL", "http://localhost:3000"), "Service-B base URL")
	flag.Parse()

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", *addr, err)
	}

	grpcServer := grpc.NewServer()
	sum.RegisterCalculatorServer(grpcServer, serversvc.New(serviceb.New(*serviceBURL)))
	reflection.Register(grpcServer) // allows tools like grpcurl to inspect the service

	log.Printf("gRPC server listening on %s (forwarding sums to %s)", *addr, *serviceBURL)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
