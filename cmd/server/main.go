package main

import (
	"flag"
	"log"
	"net"

	"example.com/service-a/gen/sum"
	serversvc "example.com/service-a/internal/server"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	addr := flag.String("addr", ":50051", "address to listen on")
	flag.Parse()

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", *addr, err)
	}

	grpcServer := grpc.NewServer()
	sum.RegisterCalculatorServer(grpcServer, &serversvc.Service{})
	reflection.Register(grpcServer) // allows tools like grpcurl to inspect the service

	log.Printf("gRPC server listening on %s", *addr)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
