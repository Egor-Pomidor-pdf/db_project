package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Egor-Pomidor-pdf/db_project/order-analytic-service/internal/app"
	"github.com/Egor-Pomidor-pdf/db_project/order-analytic-service/internal/application"
)

func TestQueryCatalog(t *testing.T) {
	files, err := queries.ReadDir("queries")
	if err != nil || len(files) != 8 || len(ordering) != len(files) {
		t.Fatal(files, err)
	}
	for _, f := range files {
		if _, _, err := statement(application.Query{Report: strings.TrimSuffix(f.Name(), ".sql")}); err != nil {
			t.Fatal(err)
		}
	}
}

func readSQL(t *testing.T, path string) string {
	t.Helper()
	buf, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(buf)
}

func randomID() string {
	var b [16]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// Use a disposable PostgreSQL 17 cluster. Roles are cluster-wide, so refuse
// to run when either role already exists.
func TestPostgresReports(t *testing.T) {
	raw := os.Getenv("ORDER_ANALYTICS_TEST_URL")
	if raw == "" {
		t.Skip("set ORDER_ANALYTICS_TEST_URL to an isolated PostgreSQL 17 instance")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	root, err := pgx.Connect(ctx, raw)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close(ctx)
	var used bool
	if err = root.QueryRow(ctx, "SELECT EXISTS(SELECT FROM pg_roles WHERE rolname IN ('order_analytics_reader','order_analytics_refresh'))").Scan(&used); err != nil || used {
		t.Fatal("need a fresh test cluster", err)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "postgres" {
		t.Fatal("expected postgres:// URL")
	}
	db := "reports_test_" + randomID()
	if _, err = root.Exec(ctx, "CREATE DATABASE "+db); err != nil {
		t.Fatal(err)
	}
	createdRoles := false
	defer func() {
		if _, err := root.Exec(context.Background(), "DROP DATABASE "+db); err != nil {
			t.Error(err)
		}
		if createdRoles {
			if _, err := root.Exec(context.Background(), "DROP ROLE order_analytics_reader, order_analytics_refresh"); err != nil {
				t.Error(err)
			}
		}
	}()
	u.Path = "/" + db
	admin, err := pgx.Connect(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(ctx)
	const base = "../../../../order-service/internal/infrastructure/storage/"
	schema := readSQL(t, base+"schema.sql")
	migration := readSQL(t, base+"analytics.sql")
	password, refreshPassword := randomID(), randomID()
	for i := 0; i < 2; i++ {
		err = pgx.BeginFunc(ctx, admin, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, schema); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "SELECT set_config('setup.reader_password',$1,true),set_config('setup.refresh_password',$2,true)", password, refreshPassword); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, migration)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		createdRoles = true
	}
	if _, err = admin.Exec(ctx, readSQL(t, "testdata/fixtures.sql")); err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("order_analytics_reader", password)
	pool, err := Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err = pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{"SELECT * FROM public.orders", "UPDATE public.orders SET total_amount=0", "REFRESH MATERIALIZED VIEW analytics.daily_sales"} {
		if _, err = pool.Exec(ctx, sql); err == nil {
			t.Errorf("reader allowed: %s", sql)
		}
	}
	u.User = url.UserPassword("order_analytics_refresh", refreshPassword)
	updater, err := pgx.Connect(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer updater.Close(ctx)
	h := app.Routes(application.Service{Reader: Reader{Pool: pool}}, "test", pool.Ping)
	get := func(t *testing.T, path string) []map[string]any {
		t.Helper()
		req := httptest.NewRequest("GET", "/order-analytics/"+path, nil)
		req.Header.Set("X-Analytics-Key", "test")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		var page struct{ Items []map[string]any }
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &page) != nil || page.Items == nil {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
		return page.Items
	}
	const dates = "?from=2026-01-01&to=2026-01-04&direction=asc"
	if rows := get(t, "sales-dynamics"+dates); len(rows) != 3 || rows[0]["revenue_kopecks"] != 0.0 {
		t.Fatal(rows)
	}
	for i := 0; i < 2; i++ {
		if _, err = updater.Exec(ctx, readSQL(t, base+"refresh-analytics.sql")); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name   string
		count  int
		fields map[string]any
	}{
		{"revenue", 2, map[string]any{"day": "2026-01-01", "revenue_kopecks": 500.0}},
		{"top-products", 2, map[string]any{"variant_id": 2.0, "revenue_kopecks": 300.0}},
		{"cancellations", 1, map[string]any{"orders_count": 4.0, "cancelled_pct": 25.0}},
		{"payment-conversion", 2, map[string]any{"paid": 1.0, "conversion_pct": 33.33}},
		{"delivery-time", 1, map[string]any{"delivered": 2.0, "p95_seconds": 3600.0}},
		{"customer-activity", 1, map[string]any{"spent_kopecks": 650.0, "completed": 2.0}},
		{"unpaid-orders", 1, map[string]any{"amount_kopecks": 300.0}},
		{"sales-dynamics", 3, map[string]any{"revenue_kopecks": 500.0, "growth_pct": nil}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := get(t, tc.name+dates)
			if len(rows) != tc.count {
				t.Fatalf("got %v", rows)
			}
			for k, v := range tc.fields {
				if actual, ok := rows[0][k]; !ok || actual != v {
					t.Errorf("want %s=%v got %v", k, v, rows)
				}
			}
		})
	}
	if rows := get(t, "sales-dynamics"+dates+"&limit=1&offset=1"); len(rows) != 1 || rows[0]["growth_pct"] != -100.0 {
		t.Fatal(rows)
	}
	if rows := get(t, "top-products"+dates+"&min_units=3"); len(rows) != 1 || rows[0]["units"] != 3.0 {
		t.Fatal(rows)
	}
	if rows := get(t, "revenue?from=2026-01-02&to=2026-01-03"); len(rows) != 0 {
		t.Fatal(rows)
	}
	if !testing.Short() {
		t.Run("plans", func(t *testing.T) {
			comparePlans(t, ctx, admin, pool, readSQL(t, base+"analytics-indexes.sql"))
		})
	}
}
