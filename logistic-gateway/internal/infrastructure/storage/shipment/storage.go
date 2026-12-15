package shipment

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Egor-Pomidor-pdf/db_project/common/events/order"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain/entity"
)

type Storage struct {
	pool *pgxpool.Pool
}

func NewStorage(pool *pgxpool.Pool) *Storage { return &Storage{pool: pool} }

func result(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.NotFound
	}
	return err
}

const shipmentColumns = "id,order_id,warehouse_id,pickup_point_id,barcode,status,version"

func scanShipment(row pgx.Row) (entity.Shipment, error) {
	var sh entity.Shipment
	err := row.Scan(&sh.ID, &sh.OrderID, &sh.Warehouse, &sh.Point, &sh.Barcode, &sh.Status, &sh.Version)
	return sh, result(err)
}

func (s *Storage) List(ctx context.Context, loc uuid.UUID) ([]entity.Shipment, error) {
	rows, err := s.pool.Query(ctx, "SELECT "+shipmentColumns+` FROM shipments WHERE warehouse_id=$1 OR pickup_point_id=$1 ORDER BY updated_at DESC LIMIT 100`, loc)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (entity.Shipment, error) { return scanShipment(row) })
}

func (s *Storage) Get(ctx context.Context, loc, id uuid.UUID) (entity.Shipment, error) {
	sh, err := scanShipment(s.pool.QueryRow(ctx, "SELECT "+shipmentColumns+" FROM shipments WHERE id=$1 AND (warehouse_id=$2 OR pickup_point_id=$2)", id, loc))
	if err != nil {
		return sh, err
	}
	rows, err := s.pool.Query(ctx, "SELECT order_item_id,variant_id,article,quantity FROM shipment_items WHERE shipment_id=$1 ORDER BY order_item_id", id)
	if err != nil {
		return sh, err
	}
	sh.Items, err = pgx.CollectRows(rows, pgx.RowToStructByPos[order.FulfillmentItem])
	return sh, err
}

func (s *Storage) Tracking(ctx context.Context, user, id uuid.UUID) ([]entity.Track, error) {
	rows, err := s.pool.Query(ctx, `SELECT operation,to_status,location_id,occurred_at,t.version FROM shipment_tracking t
 JOIN shipments s ON t.shipment_id=s.id WHERE s.order_id=$1 AND s.user_id=$2 ORDER BY t.version`, id, user)
	if err != nil {
		return nil, err
	}
	history, err := pgx.CollectRows(rows, pgx.RowToStructByPos[entity.Track])
	if err == nil && len(history) == 0 {
		return nil, domain.NotFound
	}
	return history, err
}
