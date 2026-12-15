package shipment

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	l "github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/order"
	"github.com/Egor-Pomidor-pdf/db_project/common/outbox"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain/entity"
)

func (s *Storage) Create(ctx context.Context, f order.Fulfillment) error {
	data, err := json.Marshal(f)
	if err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO processed_messages(event_id,order_id,payload) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, f.EventID, f.OrderID, data)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			var same bool
			err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM processed_messages WHERE order_id=$1
      AND payload-'event_id'-'occurred_at'=$2::jsonb-'event_id'-'occurred_at')`, f.OrderID, data).Scan(&same)
			if err != nil {
				return err
			}
			if !same {
				return domain.Conflict
			}
			return nil
		}
		sh := entity.Shipment{ID: uuid.New(), OrderID: f.OrderID, Warehouse: f.WarehouseID, Point: f.PickupPointID}
		barcode := "MKT-" + strings.ReplaceAll(sh.ID.String(), "-", "")
		_, err = tx.Exec(ctx, `INSERT INTO shipments(id,order_id,user_id,warehouse_id,pickup_point_id,barcode,status,version)
  VALUES($1,$2,$3,$4,$5,$6,'CREATED',1)`, sh.ID, f.OrderID, f.UserID, f.WarehouseID, f.PickupPointID, barcode)
		if err != nil {
			return err
		}
		for _, i := range f.Items {
			_, err = tx.Exec(ctx, "INSERT INTO shipment_items(shipment_id,order_item_id,article,variant_id,quantity) VALUES ($1,$2,$3,$4,$5)", sh.ID, i.OrderItemID, i.Article, i.VariantID, i.Quantity)
			if err != nil {
				return err
			}
		}
		return track(ctx, tx, sh.Event(l.Created), f.WarehouseID, nil, "CREATE")
	})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23503" {
		return domain.Invalid
	}
	return err
}

func track(ctx context.Context, tx pgx.Tx, e l.Transition, location uuid.UUID, scan *uuid.UUID, op string) error {
	_, err := tx.Exec(ctx, `INSERT INTO shipment_tracking(id,shipment_id,from_status,to_status,operation,location_id,scan_id,version,occurred_at)
 VALUES ($1,$2,NULLIF($3,''),$4,$5,$6,$7,$8,$9)`, e.EventID, e.ShipmentID, e.From, e.To, op, location, scan, e.Version, e.OccurredAt)
	if err != nil || e.To == l.Delivered {
		return err
	}
	kind := l.StatusChanged
	if e.To == l.Created {
		kind = l.ShipmentCreated
	}
	return outbox.EnqueueKey(ctx, tx, e.ShipmentID, e.OrderID, kind, e)
}
