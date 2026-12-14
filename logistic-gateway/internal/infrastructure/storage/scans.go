package storage

import (
	"context"
	"crypto/hmac"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	l "github.com/meindokuse/cloud-drive/common/events/logistic"
	"github.com/meindokuse/cloud-drive/logistic-gateway/internal/domain"
)

func (s Store) Issue(ctx context.Context, user, order uuid.UUID, digest []byte) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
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

const eventColumns = `t.id,s.order_id,s.id,s.warehouse_id,s.pickup_point_id,coalesce(t.from_status,''),t.to_status,t.version,t.occurred_at`

func (s Store) Scan(ctx context.Context, loc uuid.UUID, scan domain.Scan, digest func(uuid.UUID, string) []byte) (l.Transition, error) {
	var event l.Transition
	var rejected error
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		sh, err := scanShipment(tx.QueryRow(ctx, "SELECT "+shipmentColumns+" FROM shipments WHERE barcode=$1 FOR UPDATE", scan.Barcode))
		if err != nil {
			return err
		}
		var previousLocation uuid.UUID
		var previousOp string
		err = tx.QueryRow(ctx, "SELECT "+eventColumns+`,t.location_id,t.operation FROM shipment_tracking t
    JOIN shipments s ON t.shipment_id=s.id WHERE t.scan_id=$1`, scan.ID).Scan(&event.EventID, &event.OrderID, &event.ShipmentID, &event.WarehouseID, &event.PickupPointID, &event.From, &event.To, &event.Version, &event.OccurredAt, &previousLocation, &previousOp)
		if err == nil {
			if event.ShipmentID != sh.ID || previousLocation != loc || previousOp != scan.Operation {
				return domain.Conflict
			}
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		event, err = sh.Next(loc, scan.Operation)
		if err != nil {
			return err
		}
		if scan.Operation == domain.Handover {
			err = verify(ctx, tx, sh.ID, digest(sh.OrderID, scan.Code))
			if errors.Is(err, domain.InvalidCode) {
				rejected = err
				return nil
			}
			if err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `UPDATE shipments SET status=$2,version=$3,updated_at=$4,
   delivered_at=CASE WHEN $2='DELIVERED' THEN $4::timestamptz END WHERE id=$1`, sh.ID, event.To, event.Version, event.OccurredAt)
		if err != nil {
			return err
		}
		return track(ctx, tx, event, loc, &scan.ID, scan.Operation)
	})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return event, domain.Conflict
	}
	if err != nil {
		return event, err
	}
	return event, rejected
}

// Read the original delivery event so every HTTP retry carries the same ID and timestamp.
func (s Store) Pending(ctx context.Context) ([]l.Transition, error) {
	rows, err := s.Pool.Query(ctx, "SELECT "+eventColumns+` FROM shipments s JOIN shipment_tracking t ON s.id=t.shipment_id AND t.version=s.version
 WHERE s.delivered_at IS NOT NULL AND s.order_synced_at IS NULL ORDER BY s.delivered_at LIMIT 100`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[l.Transition])
}

func (s Store) Synced(ctx context.Context, id uuid.UUID) error {
	_, err := s.Pool.Exec(ctx, "UPDATE shipments SET order_synced_at=$2 WHERE id=$1 AND order_synced_at IS NULL", id, time.Now().UTC())
	return err
}
