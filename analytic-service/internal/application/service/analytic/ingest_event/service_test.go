package ingest_event

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/pkg/apperr"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/analytic"
)

func TestBatchAcceptsProducerContracts(t *testing.T) {
	user := uuid.New()
	now := time.Now().UTC().Truncate(time.Microsecond)
	order := analytic.OrderPaidPayload{OrderID: uuid.New(), AmountKopecks: 56300, CreatedAt: now}
	paid, err := analytic.NewOrderPaid(user, now.Add(time.Hour), order)
	if err != nil {
		t.Fatal(err)
	}
	registration := analytic.NewUserRegistered(user, now)
	var batch Batch
	for _, event := range []Input{registration, paid} {
		data, err := json.Marshal(event)
		if err != nil {
			t.Fatal(err)
		}
		var decoded Input
		if err = json.Unmarshal(data, &decoded); err != nil {
			t.Fatal(err)
		}
		if err = batch.Add(decoded); err != nil {
			t.Fatal(err)
		}
	}
	if len(batch.Registrations) != 1 || batch.Registrations[0] != (Registration{registration.EventID, user, now}) {
		t.Fatalf("registrations = %+v", batch.Registrations)
	}
	if len(batch.Orders) != 1 || batch.Orders[0] != (PaidOrder{paid.EventID, user, paid.Timestamp, order}) {
		t.Fatalf("orders = %+v", batch.Orders)
	}
}

func TestBatchRejectsInvalidEvents(t *testing.T) {
	now := time.Now().UTC()
	event, err := analytic.NewOrderPaid(uuid.New(), now, analytic.OrderPaidPayload{OrderID: uuid.New(), CreatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	for name, modify := range map[string]func(*Input){
		"missing user":            func(e *Input) { e.UserID = nil },
		"created without payment": func(e *Input) { e.EventType = "order.created" },
		"wrong producer":          func(e *Input) { e.Service = analytic.IdentityService },
		"missing id":              func(e *Input) { e.EventID = uuid.Nil },
		"missing timestamp":       func(e *Input) { e.Timestamp = time.Time{} },
		"before creation":         func(e *Input) { e.Timestamp = now.Add(-time.Hour) },
		"missing amount": func(e *Input) {
			e.Payload = []byte(`{"order_id":"cce0d670-7a48-4211-9c76-04e6ff25ee2b","created_at":"2020-01-01T00:00:00Z"}`)
		},
		"bad payload": func(e *Input) { e.Payload = []byte("bad") },
	} {
		t.Run(name, func(t *testing.T) {
			var batch Batch
			bad := event
			modify(&bad)
			if batch.Add(bad) == nil || len(batch.Orders)+len(batch.Registrations) != 0 {
				t.Fatal("invalid event accepted")
			}
			if err := batch.Add(event); err != nil {
				t.Fatalf("valid zero amount rejected: %v", err)
			}
		})
	}
}

func TestManualEventsCannotImpersonateProducers(t *testing.T) {
	for _, kind := range []string{analytic.UserRegistered, analytic.OrderPaid} {
		err := NewService(nil).Execute(context.Background(), Input{EventType: kind, Service: "test"})
		if !errors.Is(err, apperr.ErrInvalidInput) {
			t.Fatalf("%s: %v", kind, err)
		}
	}
}
