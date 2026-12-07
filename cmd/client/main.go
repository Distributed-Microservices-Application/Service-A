package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"example.com/service-a/gen/sum"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	addr := flag.String("addr", envOr("SERVICE_A_ADDR", "localhost:50051"), "server address")
	timeout := flag.Duration("timeout", 5*time.Second, "request timeout")
	flag.Parse()

	if flag.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "usage: client [-addr host:port] [-timeout duration] [--] <a> <b>")
		os.Exit(2)
	}

	a, err := strconv.ParseInt(flag.Arg(0), 10, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid first number %q: %v\n", flag.Arg(0), err)
		os.Exit(2)
	}
	b, err := strconv.ParseInt(flag.Arg(1), 10, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid second number %q: %v\n", flag.Arg(1), err)
		os.Exit(2)
	}

	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to connect to %s: %v\n", *addr, err)
		os.Exit(1)
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	resp, err := sum.NewCalculatorClient(conn).Add(ctx, &sum.AddRequest{A: a, B: b})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Add RPC failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("%d + %d = %d\n", a, b, resp.GetResult())
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
