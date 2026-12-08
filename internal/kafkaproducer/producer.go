package kafkaproducer

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"
)

// Producer publishes computed sums to a Kafka topic.
type Producer struct {
	writer *kafka.Writer
}

// New returns a Producer that writes messages to topic on the given brokers.
func New(brokers []string, topic string) *Producer {
	trimmed := make([]string, 0, len(brokers))
	for _, b := range brokers {
		b = strings.TrimSpace(b)
		if b != "" {
			trimmed = append(trimmed, b)
		}
	}

	return &Producer{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(trimmed...),
			Topic:        topic,
			Balancer:     &kafka.LeastBytes{},
			BatchTimeout: 10 * time.Millisecond,
			RequiredAcks: kafka.RequireAll,
			// Allow the writer to create topic metadata requests during startup
			// when the broker is reachable but topic metadata is still settling.
			WriteTimeout: 10 * time.Second,
			ReadTimeout:  10 * time.Second,
		},
	}
}

// Add publishes amount to Kafka as a JSON message.
//
// The amount is encoded as a decimal string so values outside JavaScript's
// safe-integer range survive the round trip without losing precision.
func (p *Producer) Add(ctx context.Context, amount int64) error {
	payload, err := json.Marshal(struct {
		Number string `json:"number"`
	}{Number: strconv.FormatInt(amount, 10)})
	if err != nil {
		return fmt.Errorf("encode kafka message: %w", err)
	}

	err = p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(strconv.FormatInt(amount, 10)),
		Value: payload,
	})
	if err != nil {
		return fmt.Errorf("publish sum to kafka: %w", err)
	}

	return nil
}

// Close closes the underlying Kafka writer.
func (p *Producer) Close() error {
	return p.writer.Close()
}
