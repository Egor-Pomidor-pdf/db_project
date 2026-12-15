package event

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/application/service/analytic/get_stats"
	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/application/service/analytic/ingest_event"
	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/application/service/analytic/list_events"
	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/domain/entity"
	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/infrastructure/storage/event/dao"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/analytic"
)

const createTableSQL = `
CREATE TABLE IF NOT EXISTS analytic_events (
    event_id    UUID,
    event_type  String,
    service     String,
    user_id     UUID,
    payload     String,
    timestamp   DateTime64(3, 'UTC'),
    created_at  DateTime64(3, 'UTC') DEFAULT now64(3)
) ENGINE = MergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY (event_type, service, timestamp, event_id)
SETTINGS index_granularity = 8192`

const registrationsSQL = `
CREATE TABLE IF NOT EXISTS user_registrations (
    event_id UUID,
    user_id UUID,
    registered_at DateTime64(6, 'UTC'),
    created_at DateTime64(6, 'UTC') DEFAULT now64(6)
) ENGINE = ReplacingMergeTree()
ORDER BY user_id`

const paidOrdersSQL = `
CREATE TABLE IF NOT EXISTS paid_orders (
    event_id UUID,
    user_id UUID,
    order_id UUID,
    amount_kopecks Int64,
    order_created_at DateTime64(6, 'UTC'),
    paid_at DateTime64(6, 'UTC'),
    payload String,
    created_at DateTime64(6, 'UTC') DEFAULT now64(6)
) ENGINE = ReplacingMergeTree()
ORDER BY order_id`

// FINAL hides redeliveries before background merges. Existing manual events keep their original table.
const allEvents = `(
 SELECT event_id, event_type, service, user_id, payload, timestamp, created_at FROM analytic_events
 UNION ALL
 SELECT event_id, '` + analytic.UserRegistered + `', '` + analytic.IdentityService + `', user_id, '', registered_at, created_at
 FROM user_registrations FINAL
 UNION ALL
 SELECT event_id, '` + analytic.OrderPaid + `', '` + analytic.OrderService + `', user_id, payload, paid_at, created_at
 FROM paid_orders FINAL
)`

type Storage struct {
	conn driver.Conn
}

func NewStorage(conn driver.Conn) *Storage { return &Storage{conn: conn} }

func EnsureSchema(ctx context.Context, conn driver.Conn) error {
	for _, sql := range []string{createTableSQL, registrationsSQL, paidOrdersSQL} {
		if err := conn.Exec(ctx, sql); err != nil {
			return err
		}
	}
	return nil
}

// A retry can repeat an already successful table insert. Both tables use stable business keys.
func (s *Storage) InsertBatch(ctx context.Context, batch ingest_event.Batch) error {
	if len(batch.Registrations) > 0 {
		b, err := s.conn.PrepareBatch(ctx, "INSERT INTO user_registrations (event_id,user_id,registered_at)")
		if err != nil {
			return err
		}
		for _, r := range batch.Registrations {
			if err = b.Append(r.EventID, r.UserID, r.RegisteredAt); err != nil {
				b.Abort()
				return err
			}
		}
		if err = b.Send(); err != nil {
			return err
		}
	}
	if len(batch.Orders) > 0 {
		b, err := s.conn.PrepareBatch(ctx, "INSERT INTO paid_orders (event_id,user_id,order_id,amount_kopecks,order_created_at,paid_at,payload)")
		if err != nil {
			return err
		}
		for _, o := range batch.Orders {
			payload, err := json.Marshal(o.Order)
			if err != nil {
				b.Abort()
				return err
			}
			if err = b.Append(o.EventID, o.UserID, o.Order.OrderID, o.Order.AmountKopecks, o.Order.CreatedAt, o.PaidAt, string(payload)); err != nil {
				b.Abort()
				return err
			}
		}
		return b.Send()
	}
	return nil
}

// Insert writes a single event synchronously (used by the manual HTTP endpoint).
func (s *Storage) Insert(ctx context.Context, e *entity.Event) error {
	b, err := s.conn.PrepareBatch(ctx, "INSERT INTO analytic_events")
	if err != nil {
		return fmt.Errorf("prepare batch: %w", err)
	}
	if err := b.AppendStruct(dao.FromEntity(e)); err != nil {
		b.Abort()
		return fmt.Errorf("append: %w", err)
	}
	return b.Send()
}

func (s *Storage) GetStats(ctx context.Context, from, to *time.Time) (*get_stats.Output, error) {
	where, args := buildTimeWhere(from, to)

	var total uint64
	if err := s.conn.QueryRow(ctx,
		"SELECT count() FROM "+allEvents+" WHERE "+where, args...,
	).Scan(&total); err != nil {
		return nil, fmt.Errorf("stats total: %w", err)
	}

	byType, err := s.queryGrouped(ctx, "event_type", where, args)
	if err != nil {
		return nil, fmt.Errorf("stats by event_type: %w", err)
	}

	bySvc, err := s.queryGrouped(ctx, "service", where, args)
	if err != nil {
		return nil, fmt.Errorf("stats by service: %w", err)
	}

	out := &get_stats.Output{Total: total}
	for _, r := range byType {
		out.ByEventType = append(out.ByEventType, get_stats.EventTypeCount{EventType: r.key, Count: r.count})
	}
	for _, r := range bySvc {
		out.ByService = append(out.ByService, get_stats.ServiceCount{Service: r.key, Count: r.count})
	}
	return out, nil
}

type groupRow struct {
	key   string
	count uint64
}

func (s *Storage) queryGrouped(ctx context.Context, col, where string, args []interface{}) ([]groupRow, error) {
	query := fmt.Sprintf(
		"SELECT %s, count() FROM "+allEvents+" WHERE %s GROUP BY %s ORDER BY count() DESC LIMIT 100",
		col, where, col,
	)
	rows, err := s.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []groupRow
	for rows.Next() {
		var r groupRow
		if err := rows.Scan(&r.key, &r.count); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

func (s *Storage) List(ctx context.Context, f list_events.Filter) ([]*entity.Event, int64, error) {
	where, args := buildListWhere(f)

	var total uint64
	if err := s.conn.QueryRow(ctx,
		"SELECT count() FROM "+allEvents+" WHERE "+where, args...,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("list count: %w", err)
	}

	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}

	query := fmt.Sprintf(
		"SELECT event_id, event_type, service, user_id, payload, timestamp, created_at"+
			" FROM "+allEvents+" WHERE %s ORDER BY timestamp DESC, event_id DESC LIMIT %d OFFSET %d",
		where, limit, f.Offset,
	)
	rows, err := s.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list query: %w", err)
	}
	defer rows.Close()

	var events []*entity.Event
	for rows.Next() {
		d := &dao.EventDAO{}
		if err := rows.Scan(&d.EventID, &d.EventType, &d.Service, &d.UserID, &d.Payload, &d.Timestamp, &d.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan: %w", err)
		}
		events = append(events, dao.ToEntity(d))
	}
	return events, int64(total), rows.Err()
}

func (s *Storage) Delete(ctx context.Context, id uuid.UUID) error {
	for _, table := range []string{"analytic_events", "user_registrations", "paid_orders"} {
		if err := s.conn.Exec(ctx, "DELETE FROM "+table+" WHERE event_id = ?", id); err != nil {
			return err
		}
	}
	return nil
}

// buildTimeWhere builds a WHERE clause for time-range filtering only.
func buildTimeWhere(from, to *time.Time) (string, []interface{}) {
	var conds []string
	var args []interface{}
	if from != nil {
		conds = append(conds, "timestamp >= ?")
		args = append(args, *from)
	}
	if to != nil {
		conds = append(conds, "timestamp <= ?")
		args = append(args, *to)
	}
	if len(conds) == 0 {
		return "1=1", nil
	}
	return strings.Join(conds, " AND "), args
}

func buildListWhere(f list_events.Filter) (string, []interface{}) {
	var conds []string
	var args []interface{}
	if f.EventType != nil {
		conds = append(conds, "event_type = ?")
		args = append(args, *f.EventType)
	}
	if f.Service != nil {
		conds = append(conds, "service = ?")
		args = append(args, *f.Service)
	}
	if f.UserID != nil {
		conds = append(conds, "user_id = ?")
		args = append(args, *f.UserID)
	}
	if f.From != nil {
		conds = append(conds, "timestamp >= ?")
		args = append(args, *f.From)
	}
	if f.To != nil {
		conds = append(conds, "timestamp <= ?")
		args = append(args, *f.To)
	}
	if len(conds) == 0 {
		return "1=1", nil
	}
	return strings.Join(conds, " AND "), args
}
