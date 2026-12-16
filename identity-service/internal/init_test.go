package internal

import (
	"net/http"
	"net/http/httptest"
	"testing"

	identityv1 "github.com/Egor-Pomidor-pdf/db_project/common/api/identity/v1"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/config"
)

func TestRoutesBeforeStartup(t *testing.T) {
	a := &App{cfg: &config.Config{}}
	a.initStorages()
	a.initServices()
	a.initGRPCServer()
	a.initHTTPServer()
	if _, ok := a.grpcServer.GetServiceInfo()[identityv1.Identity_ServiceDesc.ServiceName]; !ok {
		t.Fatal("identity gRPC service missing")
	}
	req := httptest.NewRequest(http.MethodGet, "/auth/validate", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	res := httptest.NewRecorder()
	a.httpServer.Handler.ServeHTTP(res, req)
	if res.Code != http.StatusUnauthorized || res.Header().Get("Access-Control-Allow-Origin") != req.Header.Get("Origin") {
		t.Fatalf("unexpected HTTP response: %d %v", res.Code, res.Header())
	}
}
