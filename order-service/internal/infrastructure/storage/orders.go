package storage

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Egor-Pomidor-pdf/db_project/common/events/analytic"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
	events "github.com/Egor-Pomidor-pdf/db_project/common/events/order"
	"github.com/Egor-Pomidor-pdf/db_project/common/outbox"
	app "github.com/Egor-Pomidor-pdf/db_project/order-service/internal/application/service/order"
	"github.com/Egor-Pomidor-pdf/db_project/order-service/internal/domain"
)

//go:embed schema.sql
var schema string

type Store struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Store { return &Store{pool} }
func (s *Store) Migrate(ctx context.Context) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(6810051)"); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, schema)
		return err
	})
}

func (s *Store) CreateWithOutbox(ctx context.Context, o *domain.Order) error {
	event := events.OrderCreated{OrderId: o.ID, UserId: o.UserID, Amount: float64(o.Total)}
	for _, item := range o.Items {
		event.ItemList = append(event.ItemList, events.Item{Id: item.ID, Article: item.Article, Count: item.Quantity})
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO orders(id,user_id,pickup_point_id,status_id,total_amount,created_at,warehouse_id)
  VALUES($1,$2,$3,(SELECT id FROM order_statuses WHERE code=$4),$5,$6,$7)`, o.ID, o.UserID, o.PickupPointID, o.Status, o.Total, o.CreatedAt, o.WarehouseID)
		if err != nil {
			return err
		}
		for pos, item := range o.Items {
			_, err = tx.Exec(ctx, `INSERT INTO order_items(id,order_id,variant_id,article,quantity,price,position) VALUES($1,$2,$3,$4,$5,$6,$7)`, item.ID, o.ID, item.VariantID, item.Article, item.Quantity, item.Price, pos)
			if err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO order_status_events(order_id,to_status_id,occurred_at,event_id,source,status_version)
 SELECT id,status_id,created_at,gen_random_uuid(),'api',1 FROM orders WHERE id=$1`, o.ID)
		if err != nil {
			return err
		}
		return outbox.Enqueue(ctx, tx, o.ID, event.EventType(), event)
	})
}

func (s *Store) Get(ctx context.Context, userID, id uuid.UUID) (*domain.Order, error) {
	o := &domain.Order{}
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT o.id,user_id,pickup_point_id,s.code,total_amount::bigint,created_at,warehouse_id,shipment_id,status_version,shipment_version FROM orders o JOIN order_statuses s ON s.id=o.status_id WHERE o.id=$1 AND user_id=$2`, id, userID).Scan(&o.ID, &o.UserID, &o.PickupPointID, &o.Status, &o.Total, &o.CreatedAt, &o.WarehouseID, &o.ShipmentID, &o.Version, &o.ShipmentVersion)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id,variant_id,article,quantity,price::bigint FROM order_items WHERE order_id=$1 ORDER BY position`, id)
		if err != nil {
			return err
		}
		o.Items, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Item, error) {
			var i domain.Item
			err := row.Scan(&i.ID, &i.VariantID, &i.Article, &i.Quantity, &i.Price)
			return i, err
		})
		if err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `SELECT s.code,h.occurred_at,h.source,h.status_version FROM order_status_events h JOIN order_statuses s ON s.id=h.to_status_id WHERE h.order_id=$1 ORDER BY h.status_version`, id)
		if err != nil {
			return err
		}
		o.History, err = pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Change])
		return err
	})
	return o, err
}

func lockOrder(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.Order, error) {
	o := &domain.Order{ID: id}
	err := tx.QueryRow(ctx, `SELECT s.code,user_id,pickup_point_id,warehouse_id,shipment_id,shipment_version,total_amount::bigint,created_at
 FROM orders o JOIN order_statuses s ON s.id=o.status_id WHERE o.id=$1 FOR UPDATE OF o`, id).
		Scan(&o.Status, &o.UserID, &o.PickupPointID, &o.WarehouseID, &o.ShipmentID, &o.ShipmentVersion, &o.Total, &o.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return o, err
}

func transition(ctx context.Context, tx pgx.Tx, o *domain.Order, next domain.Status, source string, event uuid.UUID, at time.Time) error {
	_, err := tx.Exec(ctx, `WITH changed AS (
 UPDATE orders SET status_id=(SELECT id FROM order_statuses WHERE code=$2),
 updated_at=clock_timestamp(),status_version=status_version+1,
 completed_at=CASE WHEN $2 IN ('COMPLETED','CANCELLED') THEN $3::timestamptz END
 WHERE id=$1 RETURNING id,status_id,status_version)
 INSERT INTO order_status_events(order_id,from_status_id,to_status_id,status_version,occurred_at,event_id,source)
 SELECT id,(SELECT id FROM order_statuses WHERE code=$4),status_id,status_version,$3,$5,$6 FROM changed`, o.ID, next, at, o.Status, event, source)
	if err == nil {
		o.Status = next
	}
	return err
}

func (s *Store) Cancel(ctx context.Context, user, id uuid.UUID) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		o, err := lockOrder(ctx, tx, id)
		if err != nil {
			return err
		}
		if o.UserID != user {
			return domain.ErrNotFound
		}
		if o.Status == domain.Cancelled {
			return nil
		}
		if o.Status != domain.Created {
			return domain.ErrConflict
		}
		return transition(ctx, tx, o, domain.Cancelled, "api", uuid.New(), time.Now().UTC())
	})
}

func (s *Store) ApplyPayment(ctx context.Context, d app.Delivery, id uuid.UUID, success bool) (*analytic.AnalyticEvent, error) {
	var paid *analytic.AnalyticEvent
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO processed_messages VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, d.Group, d.Topic, d.Partition, d.Offset)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		o, err := lockOrder(ctx, tx, id)
		if err != nil {
			return err
		}
		next, err := o.Status.AfterPayment(success)
		if err != nil || next == o.Status {
			return err
		}
		at := time.Now().UTC().Truncate(time.Microsecond)
		event, err := analytic.NewOrderPaid(o.UserID, at, analytic.OrderPaidPayload{OrderID: id, AmountKopecks: o.Total, CreatedAt: o.CreatedAt})
		if err != nil {
			return err
		}
		if err = transition(ctx, tx, o, next, "payment_kafka", event.EventID, at); err != nil {
			return err
		}
		paid = &event
		req := events.Fulfillment{EventID: uuid.New(), OrderID: id, WarehouseID: o.WarehouseID, PickupPointID: o.PickupPointID, UserID: o.UserID, OccurredAt: at}
		rows, err := tx.Query(ctx, "SELECT id,variant_id,article,quantity FROM order_items WHERE order_id=$1 ORDER BY position", id)
		if err != nil {
			return err
		}
		req.Items, err = pgx.CollectRows(rows, pgx.RowToStructByPos[events.FulfillmentItem])
		if err != nil {
			return err
		}
		return outbox.Enqueue(ctx, tx, id, events.FulfillmentRequested, req)
	})
	return paid, err
}

// Keep one immutable record per version. Delayed Kafka events are applied
// in sequence even when they arrive after higher versions.
func (s *Store) ApplyShipment(ctx context.Context, e logistic.Transition) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		o, err := lockOrder(ctx, tx, e.OrderID)
		if err != nil {
			return err
		}
		if o.Status == domain.Created || o.Status == domain.Cancelled || o.WarehouseID != e.WarehouseID || o.PickupPointID != e.PickupPointID || (o.ShipmentID != nil && *o.ShipmentID != e.ShipmentID) {
			return domain.ErrConflict
		}
		if e.To == logistic.Delivered && o.ShipmentVersion < e.Version-1 {
			return domain.ErrConflict
		}
		payload, err := json.Marshal(e)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `INSERT INTO shipment_inbox(order_id,version,event_id,payload) VALUES ($1,$2,$3,$4)
   ON CONFLICT DO NOTHING`, o.ID, e.Version, e.EventID, payload)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			var same bool
			err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM shipment_inbox WHERE order_id=$1 AND version=$2 AND payload=$3::jsonb)`, o.ID, e.Version, payload).Scan(&same)
			if err != nil {
				return err
			}
			if !same {
				return domain.ErrConflict
			}
			return nil
		}
		for {
			var step logistic.Transition
			err = tx.QueryRow(ctx, "SELECT payload FROM shipment_inbox WHERE order_id=$1 AND version=$2", o.ID, o.ShipmentVersion+1).Scan(&step)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			if step.ShipmentID != e.ShipmentID {
				return domain.ErrConflict
			}
			next, err := o.Status.AfterShipment(step)
			if err != nil {
				return err
			}
			if next != o.Status {
				source := "logistics_kafka"
				if step.To == logistic.Delivered {
					source = "logistics_grpc"
				}
				if err = transition(ctx, tx, o, next, source, step.EventID, step.OccurredAt); err != nil {
					return err
				}
			}
			o.ShipmentVersion = step.Version
			_, err = tx.Exec(ctx, "UPDATE orders SET shipment_id=$2,shipment_version=$3,updated_at=clock_timestamp() WHERE id=$1", o.ID, step.ShipmentID, step.Version)
			if err != nil {
				return err
			}
		}
	})
}
