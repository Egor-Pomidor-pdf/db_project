package app

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/Egor-Pomidor-pdf/db_project/order-analytic-service/internal/application"
)

type fake struct{ last application.Query }

func (f *fake) Read(_ context.Context, q application.Query) ([]json.RawMessage, error) {
	f.last = q
	return []json.RawMessage{}, nil
}

func TestReportParameters(t *testing.T) {
	f := new(fake)
	h := Routes(application.Service{Reader: f}, "test-key", nil)
	for _, tc := range []struct {
		path, key string
		want      int
	}{
		{"revenue", "", 403}, {"revenue", "other", 403}, {"unknown", "test-key", 404},
		{"revenue?limit=201", "test-key", 400}, {"revenue?offset=-1", "test-key", 400},
		{"revenue?direction=asc%20limit%201", "test-key", 400},
		{"revenue?limit=1&limit=2", "test-key", 400},
		{"revenue?from=2025-01-01&to=2025-01-01", "test-key", 400},
		{"revenue?from=2024-01-01&to=2025-01-02", "test-key", 400},
		{"revenue?from=bad", "test-key", 400}, {"revenue?min_units=2", "test-key", 400},
		{"top-products?min_units=0", "test-key", 400},
		{"top-products?to=2026-03-01&min_units=3&limit=10&offset=2&direction=asc", "test-key", 200},
	} {
		r := httptest.NewRequest("GET", "/order-analytics/"+tc.path, nil)
		r.Header.Set("X-Analytics-Key", tc.key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("%s: got %d want %d", tc.path, w.Code, tc.want)
		}
	}
	if f.last.MinUnits != 3 || !f.last.Ascending || f.last.Limit != 10 || f.last.Offset != 2 || f.last.From.Format("2006-01-02") != "2026-01-30" {
		t.Fatalf("%+v", f.last)
	}
}
