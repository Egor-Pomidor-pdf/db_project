package internal

import (
	"net/http/httptest"
	"testing"

	"github.com/Egor-Pomidor-pdf/db_project/order-service/config"
)

func TestRoutesBeforeStartup(t *testing.T) {
	t.Setenv("LOGISTICS_INTERNAL_KEY", "internal")

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	a := New(cfg)
	if err := a.initGateways(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.closeGateways)
	if err := a.initProducers(); err != nil {
		t.Fatal(err)
	}
	a.initServices()
	a.initConsumers()
	a.initGRPCServer()
	a.initHTTPServer()

	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/healthz", 200},
		{"POST", "/orders", 401},
		{"GET", "/orders/test", 401},
		{"GET", "/orders/test/history", 401},
		{"POST", "/orders/test/cancel", 401},
		{"POST", "/internal/orders/handover", 404},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		res := httptest.NewRecorder()
		a.httpServer.Handler.ServeHTTP(res, req)
		if res.Code != tc.status {
			t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, res.Code, tc.status)
		}
	}
}
