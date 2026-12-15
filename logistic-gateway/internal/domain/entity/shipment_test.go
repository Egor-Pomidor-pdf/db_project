package entity

import (
	"testing"

	"github.com/google/uuid"

	l "github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain"
)

func TestShipmentRoute(t *testing.T) {
	s := Shipment{ID: uuid.New(), Warehouse: uuid.New(), Point: uuid.New(), OrderID: uuid.New(), Status: l.Created, Version: 1}
	for _, op := range []string{"START_PROCESSING", "CONFIRM_PACKING", "DISPATCH", "RECEIVE_AT_PICKUP", Handover} {
		loc := s.Warehouse
		if op == Handover || op == "RECEIVE_AT_PICKUP" {
			loc = s.Point
		}
		if _, err := s.Next(uuid.New(), op); err != domain.Forbidden {
			t.Fatal("foreign location allowed")
		}
		e, err := s.Next(loc, op)
		if err != nil || !e.Valid() {
			t.Fatalf("%s: %+v %v", op, e, err)
		}
		s.Status, s.Version = e.To, e.Version
		if _, err = s.Next(loc, op); err != domain.Conflict {
			t.Fatal("repeated scan advanced status")
		}
	}
	if s.Status != l.Delivered {
		t.Fatal(s.Status)
	}
}
