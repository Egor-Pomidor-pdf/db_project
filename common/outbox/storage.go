package outbox

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Enqueue persists the exact Kafka value in the business transaction.
func Enqueue(ctx context.Context, tx pgx.Tx, id uuid.UUID, kind string, event any) error {
	return EnqueueKey(ctx, tx, id, id, kind, event)
}

func EnqueueKey(ctx context.Context, tx pgx.Tx, id, key uuid.UUID, kind string, event any) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "INSERT INTO outbox(aggregate_id,partition_key,event_type,payload) VALUES ($1,$2,$3,$4)", id, key, kind, payload)
	return err
}

type pending struct {
	ID      int64
	EventID string
	Key     uuid.UUID
	Type    string
	Payload []byte
}

// One publisher owns a batch until ACK. A rollback releases the lock and
// leaves unconfirmed rows available to the next replica.
func (p Publisher) publishBatch(ctx context.Context, pool *pgxpool.Pool, producer sender) (int, error) {
	var count int
	var sendErr error
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var locked bool
		if err := tx.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock(6810052)").Scan(&locked); err != nil || !locked {
			return err
		}
		batch, err := p.collect(ctx, func(after int64, limit int) ([]pending, error) {
			rows, err := tx.Query(ctx, `SELECT id,COALESCE(payload->>'event_id',''),partition_key,event_type,payload
      FROM outbox WHERE published_at IS NULL AND id > $1 ORDER BY id LIMIT $2`, after, limit)
			if err != nil {
				return nil, err
			}
			return pgx.CollectRows(rows, pgx.RowToStructByPos[pending])
		})
		if err != nil || len(batch) == 0 {
			return err
		}
		ids, failure := p.send(producer, batch)
		sendErr = failure
		count = len(ids)
		if count == 0 {
			return nil
		}
		_, err = tx.Exec(ctx, "UPDATE outbox SET published_at=clock_timestamp() WHERE id=ANY($1)", ids)
		return err
	})
	if err != nil {
		return 0, err
	}
	return count, sendErr
}

func (p Publisher) collect(ctx context.Context, read func(int64, int) ([]pending, error)) ([]pending, error) {
	var after int64
	var buffer []pending
	deadline := time.Now().Add(p.FlushInterval)
	for {
		rows, err := read(after, p.BatchSize-len(buffer))
		if err != nil {
			return nil, err
		}
		buffer = append(buffer, rows...)
		if len(buffer) == 0 || len(buffer) >= p.BatchSize || !time.Now().Before(deadline) {
			return buffer, nil
		}
		after = buffer[len(buffer)-1].ID
		pause(ctx, min(p.PollInterval, time.Until(deadline)))
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
}
