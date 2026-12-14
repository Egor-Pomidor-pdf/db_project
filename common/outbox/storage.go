package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Enqueue persists the exact Kafka value in the business transaction.
func Enqueue(ctx context.Context, tx pgx.Tx, id uuid.UUID, kind string, event any) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "INSERT INTO outbox(aggregate_id,event_type,payload) VALUES ($1,$2,$3)", id, kind, payload)
	return err
}

type pending struct {
	ID          int64
	EventID     string
	AggregateID uuid.UUID
	Type        string
	Payload     []byte
	CreatedAt   time.Time
}

// publishNext holds the publisher lock until the broker confirms one record.
// Each successful send commits independently of failures later in the batch.
func publishNext(ctx context.Context, pool *pgxpool.Pool, send func(pending) error) (bool, error) {
	var sent bool
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var locked bool
		if err := tx.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock(6810052)").Scan(&locked); err != nil || !locked {
			return err
		}
		var e pending
		err := tx.QueryRow(ctx, `SELECT id, COALESCE(payload->>'event_id',''), aggregate_id, event_type, payload, created_at
			FROM outbox WHERE published_at IS NULL ORDER BY id LIMIT 1`).
			Scan(&e.ID, &e.EventID, &e.AggregateID, &e.Type, &e.Payload, &e.CreatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if err = send(e); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE outbox SET published_at=clock_timestamp() WHERE id=$1", e.ID)
		sent = err == nil
		return err
	})
	return sent, err
}
