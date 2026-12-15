package shipment

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	l "github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain/entity"
)

const eventColumns = `t.id,s.order_id,s.id,s.warehouse_id,s.pickup_point_id,coalesce(t.from_status,''),t.to_status,t.version,t.occurred_at`

func (s *Storage) Scan(ctx context.Context, loc uuid.UUID, scan entity.Scan, digest func(uuid.UUID, string) []byte) (l.Transition, error) {
	var event l.Transition
	var rejected error
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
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
		if scan.Operation == entity.Handover {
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
