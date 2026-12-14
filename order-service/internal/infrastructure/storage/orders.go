package storage

import (
	"context"
	_ "embed"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/meindokuse/cloud-drive/common/events/analytic"
	events "github.com/meindokuse/cloud-drive/common/events/order"
	"github.com/meindokuse/cloud-drive/common/outbox"
	app "github.com/meindokuse/cloud-drive/order-service/internal/application/service/order"
	"github.com/meindokuse/cloud-drive/order-service/internal/domain"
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
		_, err := tx.Exec(ctx, `INSERT INTO orders(id,user_id,address_id,status_id,total_amount,created_at)
  VALUES($1,$2,$3,(SELECT id FROM order_statuses WHERE code=$4),$5,$6)`, o.ID, o.UserID, o.AddressID, o.Status, o.Total, o.CreatedAt)
		if err != nil {
			return err
		}
		for pos, item := range o.Items {
			_, err = tx.Exec(ctx, `INSERT INTO order_items(id,order_id,variant_id,article,quantity,price,position) VALUES($1,$2,$3,$4,$5,$6,$7)`, item.ID, o.ID, item.VariantID, item.Article, item.Quantity, item.Price, pos)
			if err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO order_status_history(order_id,status_id,changed_at) SELECT id,status_id,created_at FROM orders WHERE id=$1`, o.ID)
		if err != nil {
			return err
		}
		return outbox.Enqueue(ctx, tx, o.ID, event.EventType(), event)
	})
}

func (s *Store) Get(ctx context.Context, userID, id uuid.UUID) (*domain.Order, error) {
	o := &domain.Order{}
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT o.id,user_id,address_id,s.code,total_amount::bigint,created_at FROM orders o JOIN order_statuses s ON s.id=o.status_id WHERE o.id=$1 AND user_id=$2`, id, userID).Scan(&o.ID, &o.UserID, &o.AddressID, &o.Status, &o.Total, &o.CreatedAt)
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
		rows, err = tx.Query(ctx, `SELECT s.code,h.changed_at FROM order_status_history h JOIN order_statuses s ON s.id=h.status_id WHERE h.order_id=$1 ORDER BY h.changed_at,h.id`, id)
		if err != nil {
			return err
		}
		o.History, err = pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Change])
		return err
	})
	return o, err
}

func (s *Store) ApplyPayment(ctx context.Context, d app.Delivery, id uuid.UUID, success bool) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO processed_messages VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, d.Group, d.Topic, d.Partition, d.Offset)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		var status domain.Status
		var userID uuid.UUID
		order := analytic.OrderPaidPayload{OrderID: id}
		err = tx.QueryRow(ctx, `SELECT s.code, o.user_id, o.total_amount::bigint, o.created_at
			FROM orders o JOIN order_statuses s ON s.id=o.status_id
			WHERE o.id=$1 FOR UPDATE OF o`, id).
			Scan(&status, &userID, &order.AmountKopecks, &order.CreatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		next, err := status.AfterPayment(success)
		if err != nil || next == status {
			return err
		}
		var paidAt time.Time
		err = tx.QueryRow(ctx, `WITH changed AS (
			UPDATE orders SET status_id=(SELECT id FROM order_statuses WHERE code=$2)
			WHERE id=$1 RETURNING id,status_id
		)
		INSERT INTO order_status_history(order_id,status_id,changed_at)
		SELECT id,status_id,clock_timestamp() FROM changed RETURNING changed_at`, id, next).Scan(&paidAt)
		if err != nil || next != domain.Paid {
			return err
		}
		event, err := analytic.NewOrderPaid(userID, paidAt, order)
		if err != nil {
			return err
		}
		return outbox.Enqueue(ctx, tx, id, event.EventType, event)
	})
}
