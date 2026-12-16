package internal

import (
	"net/http/httptest"
	"testing"

	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/config"
)

func TestRoutesBeforeStartup(t *testing.T) {
	t.Setenv("LOGISTICS_INTERNAL_KEY", "internal")
	t.Setenv("SCANNER_KEYS", `{"scanner":"20000000-0000-4000-8000-000000000001"}`)
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	a := New(cfg)
	a.initStorages()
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
		{"GET", "/logistics/orders/test/tracking", 401},
		{"POST", "/logistics/orders/test/pickup-code", 401},
		{"GET", "/logistics/operator/shipments", 401},
		{"GET", "/logistics/operator/shipments/test", 401},
		{"GET", "/logistics/operator/shipments/test/label", 401},
		{"POST", "/logistics/operator/scans", 401},
		{"GET", "/logistics/pickup-points/invalid", 400},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		res := httptest.NewRecorder()
		a.httpServer.Handler.ServeHTTP(res, req)
		if res.Code != tc.status {
			t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, res.Code, tc.status)
		}
	}
}
