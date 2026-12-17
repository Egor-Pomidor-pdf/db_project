package storage

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Egor-Pomidor-pdf/db_project/order-analytic-service/internal/application"
)

//go:embed queries/*.sql
var queries embed.FS

// Only constant SQL identifiers are allowed here. Secondary keys make pages stable.
var ordering = map[string]struct{ primary, tie string }{
	"revenue":            {"day", ""},
	"top-products":       {"revenue_kopecks", ", article, variant_id"},
	"cancellations":      {"cancelled_pct", ", pickup_point_id"},
	"payment-conversion": {"day", ""},
	"delivery-time":      {"p95_seconds", ", pickup_point_id"},
	"customer-activity":  {"spent_kopecks", ", user_id"},
	"unpaid-orders":      {"created_at", ", id"},
	"sales-dynamics":     {"day", ""},
}

type Reader struct{ Pool *pgxpool.Pool }

func Open(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, errors.New("invalid database configuration")
	}
	cfg.MaxConns = 4
	params := cfg.ConnConfig.RuntimeParams
	params["timezone"] = "UTC"
	params["statement_timeout"] = "8000"
	params["default_transaction_read_only"] = "on"
	cfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
		var ok bool
		err := c.QueryRow(ctx, `SELECT current_user='order_analytics_reader'
   AND has_table_privilege('analytics.order_facts','SELECT')
   AND has_table_privilege('analytics.daily_sales','SELECT')
   AND NOT has_table_privilege('public.orders','UPDATE')`).Scan(&ok)
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("expected restricted analytics reader")
		}
		return nil
	}
	return pgxpool.NewWithConfig(ctx, cfg)
}

func statement(q application.Query) (string, []any, error) {
	order, ok := ordering[q.Report]
	if !ok {
		return "", nil, application.ErrInvalid
	}
	body, err := queries.ReadFile("queries/" + q.Report + ".sql")
	if err != nil {
		return "", nil, err
	}
	direction := "DESC"
	if q.Ascending {
		direction = "ASC"
	}
	sql := fmt.Sprintf("SELECT row_to_json(r) FROM (%s) r ORDER BY r.%s %s NULLS LAST%s LIMIT $3 OFFSET $4", body, order.primary, direction, order.tie)
	args := []any{q.From, q.To, q.Limit, q.Offset}
	if q.Report == "top-products" {
		args = append(args, q.MinUnits)
	}
	return sql, args, nil
}

func (r Reader) Read(ctx context.Context, q application.Query) ([]json.RawMessage, error) {
	sql, args, err := statement(q)
	if err != nil {
		return nil, err
	}
	rows, err := r.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
}
