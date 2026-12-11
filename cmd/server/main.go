package main

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"example.com/service-a/gen/sum"
	"example.com/service-a/internal/kafkaproducer"
	"example.com/service-a/internal/metrics"
	"example.com/service-a/internal/outbox"
	serversvc "example.com/service-a/internal/server"
	_ "github.com/jackc/pgx/v5/stdlib"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	addr := flag.String("addr", envOr("LISTEN_ADDR", ":50051"), "address to listen on")
	metricsAddr := flag.String("metrics-addr", envOr("METRICS_ADDR", ":9101"), "address for the Prometheus metrics/health HTTP server")
	brokers := flag.String("kafka-brokers", envOr("KAFKA_BROKERS", "localhost:9092"), "comma-separated Kafka broker addresses")
	topic := flag.String("kafka-topic", envOr("KAFKA_TOPIC", "service-a.sums"), "Kafka topic to publish sums to")
	dbURL := flag.String("database-url", envOr("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/service_a?sslmode=disable"), "PostgreSQL connection string for the outbox DB")
	flag.Parse()

	db, err := sql.Open("pgx", *dbURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := waitForDB(ctx, db); err != nil {
		log.Fatalf("database not ready: %v", err)
	}

	store := outbox.NewStore(db)
	if err := store.EnsureSchema(ctx); err != nil {
		log.Fatalf("ensure outbox schema: %v", err)
	}

	producer := kafkaproducer.New(splitCSV(*brokers), *topic)
	defer func() {
		if err := producer.Close(); err != nil {
			log.Printf("failed to close kafka producer: %v", err)
		}
	}()

	worker := outbox.NewWorker(store, producer, 3*time.Second, 100, log.Default()).WithMetrics(metrics.Default)
	go worker.Run(ctx)

	// Lightweight HTTP server for Prometheus scraping and health checks.
	mux := http.NewServeMux()
	mux.Handle("/metrics", metrics.Default.HTTPHandler())
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.PingContext(r.Context()); err != nil {
			http.Error(w, "db unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	metricsSrv := &http.Server{Addr: *metricsAddr, Handler: mux}
	go func() {
		log.Printf("metrics server listening on %s (/metrics, /healthz)", *metricsAddr)
		if err := metricsSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("metrics server error: %v", err)
		}
	}()

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", *addr, err)
	}

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
			resp, err := handler(ctx, req)
			code := "OK"
			if err != nil {
				// Avoid importing status codes package here; keep label low-cardinality.
				code = "ERROR"
			}
			metrics.Default.IncGRPCRequest(info.FullMethod, code)
			return resp, err
		}),
	)
	sum.RegisterCalculatorServer(grpcServer, serversvc.New(store))
	reflection.Register(grpcServer) // allows tools like grpcurl to inspect the service

	go func() {
		<-ctx.Done()
		log.Printf("shutdown signal received, stopping gRPC server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = metricsSrv.Shutdown(shutdownCtx)
		grpcServer.GracefulStop()
	}()

	log.Printf("gRPC server listening on %s (outbox -> Kafka topic %q on %s, poll every 3s)", *addr, *topic, *brokers)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func waitForDB(ctx context.Context, db *sql.DB) error {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	var lastErr error
	for {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		lastErr = db.PingContext(pingCtx)
		cancel()
		if lastErr == nil {
			return nil
		}
		log.Printf("waiting for database: %v", lastErr)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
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
