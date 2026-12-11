package outbox

import (
	"context"
	"log"
	"time"

	"example.com/service-a/internal/metrics"
)

// Publisher publishes a claimed outbox amount to the downstream transport (Kafka).
type Publisher interface {
	PublishAmount(ctx context.Context, amount string) error
}

type Worker struct {
	store     *Store
	publisher Publisher
	interval  time.Duration
	batchSize int
	logger    *log.Logger
	metrics   *metrics.Registry
}

func NewWorker(store *Store, publisher Publisher, interval time.Duration, batchSize int, logger *log.Logger) *Worker {
	if interval <= 0 {
		interval = 3 * time.Second
	}
	if batchSize <= 0 {
		batchSize = 100
	}
	if logger == nil {
		logger = log.Default()
	}
	return &Worker{
		store:     store,
		publisher: publisher,
		interval:  interval,
		batchSize: batchSize,
		logger:    logger,
		metrics:   metrics.Default,
	}
}

func (w *Worker) WithMetrics(reg *metrics.Registry) *Worker {
	if reg != nil {
		w.metrics = reg
	}
	return w
}

// Run executes pending outbox messages every interval until ctx is canceled.
func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	// Run once immediately on startup.
	w.drainOnce(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.drainOnce(ctx)
		}
	}
}

func (w *Worker) drainOnce(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		msgs, err := w.store.ClaimPending(ctx, w.batchSize)
		if err != nil {
			// Don't spam logs too hard, but make failures visible.
			w.logger.Printf("outbox worker: claim pending: %v", err)
			return
		}
		if len(msgs) == 0 {
			return
		}
		if w.metrics != nil {
			w.metrics.AddOutboxClaimed(len(msgs))
		}

		for _, msg := range msgs {
			if err := w.publisher.PublishAmount(ctx, msg.Amount); err != nil {
				w.logger.Printf("outbox worker: publish id=%d amount=%s failed: %v", msg.ID, msg.Amount, err)
				if w.metrics != nil {
					w.metrics.IncOutboxFailed()
				}
				_ = w.store.MarkFailed(ctx, msg.ID, err)
				// Stop this cycle on publish failure to preserve order and avoid hammering Kafka.
				return
			}
			if err := w.store.MarkSent(ctx, msg.ID); err != nil {
				w.logger.Printf("outbox worker: mark sent id=%d failed: %v", msg.ID, err)
				return
			}
			if w.metrics != nil {
				w.metrics.IncOutboxPublished()
			}
		}

		// If we got a full batch, there may be more.
		if len(msgs) < w.batchSize {
			return
		}
	}
}
