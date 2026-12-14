package storage

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	l "github.com/meindokuse/cloud-drive/common/events/logistic"
	"github.com/meindokuse/cloud-drive/common/events/order"
	"github.com/meindokuse/cloud-drive/common/outbox"
	"github.com/meindokuse/cloud-drive/logistic-gateway/internal/domain"
)

//go:embed schema.sql
var schema string

type Store struct{ Pool *pgxpool.Pool }

func (s Store) Init(ctx context.Context) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(6810051)"); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, schema)
		return err
	})
}

func result(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.NotFound
	}
	return err
}

func (s Store) Create(ctx context.Context, f order.Fulfillment) error {
	data, err := json.Marshal(f)
	if err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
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
		sh := domain.Shipment{ID: uuid.New(), OrderID: f.OrderID, Warehouse: f.WarehouseID, Point: f.PickupPointID}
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

func (s Store) Points(ctx context.Context, city string) ([]domain.Point, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id,city,address,work_hours,is_active FROM pickup_points WHERE is_active AND ($1='' OR city=$1) ORDER BY id`, city)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Point])
}

func (s Store) Point(ctx context.Context, id uuid.UUID) (domain.Point, error) {
	var p domain.Point
	err := s.Pool.QueryRow(ctx, "SELECT id,city,address,work_hours,is_active FROM pickup_points WHERE id=$1", id).Scan(&p.ID, &p.City, &p.Address, &p.Hours, &p.Active)
	return p, result(err)
}

const shipmentColumns = "id,order_id,warehouse_id,pickup_point_id,barcode,status,version"

func scanShipment(row pgx.Row) (domain.Shipment, error) {
	var sh domain.Shipment
	err := row.Scan(&sh.ID, &sh.OrderID, &sh.Warehouse, &sh.Point, &sh.Barcode, &sh.Status, &sh.Version)
	return sh, result(err)
}

func (s Store) List(ctx context.Context, loc uuid.UUID) ([]domain.Shipment, error) {
	rows, err := s.Pool.Query(ctx, "SELECT "+shipmentColumns+` FROM shipments WHERE warehouse_id=$1 OR pickup_point_id=$1 ORDER BY updated_at DESC LIMIT 100`, loc)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Shipment, error) { return scanShipment(row) })
}

func (s Store) Get(ctx context.Context, loc, id uuid.UUID) (domain.Shipment, error) {
	sh, err := scanShipment(s.Pool.QueryRow(ctx, "SELECT "+shipmentColumns+" FROM shipments WHERE id=$1 AND (warehouse_id=$2 OR pickup_point_id=$2)", id, loc))
	if err != nil {
		return sh, err
	}
	rows, err := s.Pool.Query(ctx, "SELECT order_item_id,variant_id,article,quantity FROM shipment_items WHERE shipment_id=$1 ORDER BY order_item_id", id)
	if err != nil {
		return sh, err
	}
	sh.Items, err = pgx.CollectRows(rows, pgx.RowToStructByPos[order.FulfillmentItem])
	return sh, err
}

func (s Store) Tracking(ctx context.Context, user, id uuid.UUID) ([]domain.Track, error) {
	rows, err := s.Pool.Query(ctx, `SELECT operation,to_status,location_id,occurred_at,t.version FROM shipment_tracking t
 JOIN shipments s ON t.shipment_id=s.id WHERE s.order_id=$1 AND s.user_id=$2 ORDER BY t.version`, id, user)
	if err != nil {
		return nil, err
	}
	history, err := pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Track])
	if err == nil && len(history) == 0 {
		return nil, domain.NotFound
	}
	return history, err
}
