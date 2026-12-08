package main

import (
	"flag"
	"log"
	"net"
	"os"
	"strings"

	"example.com/service-a/gen/sum"
	"example.com/service-a/internal/kafkaproducer"
	serversvc "example.com/service-a/internal/server"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	addr := flag.String("addr", envOr("LISTEN_ADDR", ":50051"), "address to listen on")
	brokers := flag.String("kafka-brokers", envOr("KAFKA_BROKERS", "localhost:9092"), "comma-separated Kafka broker addresses")
	topic := flag.String("kafka-topic", envOr("KAFKA_TOPIC", "service-a.sums"), "Kafka topic to publish sums to")
	flag.Parse()

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", *addr, err)
	}

	producer := kafkaproducer.New(splitCSV(*brokers), *topic)
	defer func() {
		if err := producer.Close(); err != nil {
			log.Printf("failed to close kafka producer: %v", err)
		}
	}()

	grpcServer := grpc.NewServer()
	sum.RegisterCalculatorServer(grpcServer, serversvc.New(producer))
	reflection.Register(grpcServer) // allows tools like grpcurl to inspect the service

	log.Printf("gRPC server listening on %s (publishing sums to Kafka topic %q on %s)", *addr, *topic, *brokers)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
