package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"

	l "github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
)

func TestOrderFlow(t *testing.T) {
	status, err := Created.AfterPayment(true)
	if err != nil || status != Paid {
		t.Fatal(status, err)
	}
	e := l.Transition{OrderID: uuid.New(), WarehouseID: uuid.New(), PickupPointID: uuid.New(), ShipmentID: uuid.New(), OccurredAt: time.Now()}
	expected := []Status{Paid, Processing, Packed, InDelivery, Ready, Completed}
	for i, next := range []string{l.Created, l.Processing, l.Packed, l.Transit, l.Ready, l.Delivered} {
		e.EventID = uuid.New()
		e.From, e.To, e.Version = e.To, next, int64(i+1)
		if _, err := Created.AfterShipment(e); err == nil {
			t.Fatal("unpaid order advanced")
		}
		status, err = status.AfterShipment(e)
		if err != nil || status != expected[i] {
			t.Fatal(status, err)
		}
		if repeat, err := status.AfterPayment(true); err != nil || repeat != status {
			t.Fatal("duplicate payment")
		}
	}
	if _, err = Cancelled.AfterPayment(true); err != ErrCancelledPayment {
		t.Fatal(err)
	}
}
