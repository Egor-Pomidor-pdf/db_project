package storage

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Egor-Pomidor-pdf/db_project/order-analytic-service/internal/application"
)

type explainNode struct {
	Type     string `json:"Node Type"`
	Index    string `json:"Index Name"`
	Relation string `json:"Relation Name"`
	Hits     int    `json:"Shared Hit Blocks"`
	Reads    int    `json:"Shared Read Blocks"`
	Plans    []explainNode
}

func (n explainNode) scans() []string {
	var out []string
	if n.Relation != "" || n.Index != "" {
		out = append(out, strings.TrimSpace(n.Type+" "+n.Relation+" "+n.Index))
	}
	for _, child := range n.Plans {
		out = append(out, child.scans()...)
	}
	return out
}

type explainResult struct {
	Millis float64 `json:"Execution Time"`
	Plan   explainNode
}

func measure(t *testing.T, run func() pgx.Row) {
	t.Helper()
	var samples []explainResult
	for i := 0; i < 6; i++ {
		var plan []explainResult
		if err := run().Scan(&plan); err != nil {
			t.Fatal(err)
		}
		if i > 0 {
			samples = append(samples, plan[0])
		}
	}
	slices.SortFunc(samples, func(a, b explainResult) int {
		return cmp.Compare(a.Millis, b.Millis)
	})
	p := samples[2]
	t.Logf("%.3f ms hit=%d read=%d scans=%v", p.Millis, p.Plan.Hits, p.Plan.Reads, p.Plan.scans())
}

// Compare identical report SQL and result pages before and after the migration.
func comparePlans(t *testing.T, ctx context.Context, admin *pgx.Conn, pool *pgxpool.Pool, indexes string) {
	load := readSQL(t, "testdata/load.sql")
	if tag, err := admin.Exec(ctx, load, 100000); err != nil || tag.RowsAffected() != 100000 {
		t.Fatal(tag, err)
	}
	for _, table := range []string{"orders", "order_items", "order_statuses"} {
		if _, err := admin.Exec(ctx, "VACUUM ANALYZE "+table); err != nil {
			t.Fatal(err)
		}
	}
	const explain = "EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) "
	from := time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC)
	before := map[string]string{}
	for _, phase := range []string{"before", "after"} {
		if phase == "after" {
			for _, ddl := range strings.Split(indexes, ";") {
				if strings.TrimSpace(ddl) == "" {
					continue
				}
				if _, err := admin.Exec(ctx, ddl); err != nil {
					t.Fatal(err)
				}
			}
		}
		for _, report := range []string{"revenue", "top-products", "cancellations"} {
			q := application.Query{Report: report, From: from, To: from.AddDate(0, 0, 1), Limit: 50, MinUnits: 1}
			sql, args, err := statement(q)
			if err != nil {
				t.Fatal(err)
			}
			rows, err := (Reader{pool}).Read(ctx, q)
			if err != nil || len(rows) == 0 {
				t.Fatal(report, err)
			}
			data, err := json.Marshal(rows)
			if err != nil {
				t.Fatal(err)
			}
			if phase == "before" {
				before[report] = string(data)
			} else if string(data) != before[report] {
				t.Fatal(report, "changed results")
			}
			t.Log(phase, report)
			measure(t, func() pgx.Row { return pool.QueryRow(ctx, explain+sql, args...) })
		}
		// Rolls back every sample, leaving the same number of live orders.
		t.Log(phase, "insert 1000 orders")
		tx, err := admin.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, "SAVEPOINT batch"); err != nil {
			t.Fatal(err)
		}
		measure(t, func() pgx.Row {
			if _, err := tx.Exec(ctx, "ROLLBACK TO batch"); err != nil {
				t.Fatal(err)
			}
			return tx.QueryRow(ctx, explain+`INSERT INTO orders (id,user_id,pickup_point_id,warehouse_id,status_id,total_amount,created_at)
     SELECT gen_random_uuid(),user_id,pickup_point_id,warehouse_id,1,total_amount,created_at FROM orders LIMIT 1000`)
		})
		if err := tx.Rollback(ctx); err != nil {
			t.Fatal(err)
		}
	}
}
