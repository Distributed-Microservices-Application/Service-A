package outbox

import (
	"context"
	"database/sql"
	"fmt"
)

type Message struct {
	ID     int64
	Amount string
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) EnsureSchema(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS outbox_messages (
			id BIGSERIAL PRIMARY KEY,
			amount TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending',
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			sent_at TIMESTAMPTZ NULL,
			last_error TEXT NULL
		);
		CREATE INDEX IF NOT EXISTS outbox_messages_status_created_idx
			ON outbox_messages (status, created_at);
	`)
	if err != nil {
		return fmt.Errorf("ensure outbox schema: %w", err)
	}
	return nil
}

// Add inserts a pending outbox message. This satisfies server.Adder and is the
// DB outbox write that happens before the message is delivered to Kafka by the worker.
func (s *Store) Add(ctx context.Context, amount int64) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO outbox_messages (amount, status) VALUES ($1, 'pending')`,
		fmt.Sprintf("%d", amount),
	)
	if err != nil {
		return fmt.Errorf("enqueue outbox message: %w", err)
	}
	return nil
}

// ClaimPending marks a batch of pending messages as processing and returns them.
// This prevents double-publishing when multiple workers exist.
func (s *Store) ClaimPending(ctx context.Context, limit int) ([]Message, error) {
	rows, err := s.db.QueryContext(ctx, `
		UPDATE outbox_messages
		SET status = 'processing'
		WHERE id IN (
			SELECT id
			FROM outbox_messages
			WHERE status IN ('pending', 'processing')
			ORDER BY created_at, id
			LIMIT $1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id, amount
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("claim pending outbox messages: %w", err)
	}
	defer rows.Close()

	var msgs []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.Amount); err != nil {
			return nil, fmt.Errorf("scan outbox message: %w", err)
		}
		msgs = append(msgs, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate outbox messages: %w", err)
	}
	return msgs, nil
}

func (s *Store) MarkSent(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE outbox_messages SET status = 'sent', sent_at = now(), last_error = NULL WHERE id = $1`,
		id,
	)
	if err != nil {
		return fmt.Errorf("mark outbox message sent: %w", err)
	}
	return nil
}

func (s *Store) MarkFailed(ctx context.Context, id int64, sendErr error) error {
	msg := ""
	if sendErr != nil {
		msg = sendErr.Error()
	}
	_, err := s.db.ExecContext(ctx,
		`UPDATE outbox_messages SET status = 'pending', last_error = $2 WHERE id = $1`,
		id, msg,
	)
	if err != nil {
		return fmt.Errorf("mark outbox message failed: %w", err)
	}
	return nil
}
