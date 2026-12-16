package shipment

import (
	"context"
	"crypto/hmac"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	l "github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain"
)

func (s *Storage) Issue(ctx context.Context, user, order uuid.UUID, digest []byte) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var id uuid.UUID
		var status string
		err := tx.QueryRow(ctx, "SELECT id,status FROM shipments WHERE user_id=$1 AND order_id=$2 FOR UPDATE", user, order).Scan(&id, &status)
		if err != nil {
			return result(err)
		}
		if status != l.Ready {
			return domain.Conflict
		}
		tag, err := tx.Exec(ctx, `INSERT INTO pickup_codes(shipment_id,digest,expires_at)
  VALUES($1,$2,now()+interval '10 minutes')
  ON CONFLICT(shipment_id) DO UPDATE SET digest=$2,issued_at=now(),expires_at=excluded.expires_at,attempts=0
  WHERE pickup_codes.issued_at<now()-interval '30 seconds'`, id, digest)
		if err == nil && tag.RowsAffected() == 0 {
			return domain.Limited
		}
		return err
	})
}

// A failed code attempt must commit its counter without updating the shipment.
func verify(ctx context.Context, tx pgx.Tx, id uuid.UUID, digest []byte) error {
	var saved []byte
	var attempts int
	err := tx.QueryRow(ctx, `SELECT digest,attempts FROM pickup_codes WHERE shipment_id=$1 AND used_at IS NULL AND expires_at>clock_timestamp() FOR UPDATE`, id).Scan(&saved, &attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.InvalidCode
	}
	if err != nil {
		return err
	}
	if attempts >= 5 {
		return domain.Limited
	}
	if !hmac.Equal(saved, digest) {
		if _, err = tx.Exec(ctx, "UPDATE pickup_codes SET attempts=attempts+1 WHERE shipment_id=$1", id); err != nil {
			return err
		}
		return domain.InvalidCode
	}
	_, err = tx.Exec(ctx, "UPDATE pickup_codes SET used_at=clock_timestamp() WHERE shipment_id=$1", id)
	return err
}

// Read the original delivery event so every gRPC retry carries the same ID and timestamp.
func (s *Storage) Pending(ctx context.Context) ([]l.Transition, error) {
	rows, err := s.pool.Query(ctx, "SELECT "+eventColumns+` FROM shipments s JOIN shipment_tracking t ON s.id=t.shipment_id AND t.version=s.version
 WHERE s.delivered_at IS NOT NULL AND s.order_synced_at IS NULL ORDER BY s.delivered_at LIMIT 100`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[l.Transition])
}

func (s *Storage) Synced(ctx context.Context, id uuid.UUID) error {
	_, err := s.pool.Exec(ctx, "UPDATE shipments SET order_synced_at=$2 WHERE id=$1 AND order_synced_at IS NULL", id, time.Now().UTC())
	return err
}
