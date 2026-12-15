package pickup

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	pickups "github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/application/service/pickup"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain/entity"
)

type catalog struct{ point entity.PickupPoint }

func (c catalog) ListActive(_ context.Context, city string) ([]entity.PickupPoint, error) {
	if city != c.point.City {
		return []entity.PickupPoint{}, nil
	}
	return []entity.PickupPoint{c.point}, nil
}

func (c catalog) FindByID(_ context.Context, id uuid.UUID) (entity.PickupPoint, error) {
	if id != c.point.ID {
		return entity.PickupPoint{}, domain.NotFound
	}
	return c.point, nil
}

func TestPublicPickupCatalog(t *testing.T) {
	point := entity.PickupPoint{ID: uuid.New(), City: "Moscow", Address: "Market 1", Hours: "09-18", Active: true}
	router := gin.New()
	New(pickups.New(catalog{point})).Routes(router.Group("/logistics/pickup-points"))
	get := func(path string, status int) []byte {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/logistics/pickup-points"+path, nil)
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s: got %d, want %d", path, res.Code, status)
		}
		return res.Body.Bytes()
	}
	var points []entity.PickupPoint
	if err := json.Unmarshal(get("?city=Moscow", 200), &points); err != nil || len(points) != 1 || points[0] != point {
		t.Fatalf("unexpected city results: %v %v", points, err)
	}
	var found entity.PickupPoint
	if err := json.Unmarshal(get("/"+point.ID.String(), 200), &found); err != nil || found != point {
		t.Fatalf("unexpected point: %v %v", found, err)
	}
	get("/"+uuid.NewString(), 404)
	get("/invalid", 400)
}
