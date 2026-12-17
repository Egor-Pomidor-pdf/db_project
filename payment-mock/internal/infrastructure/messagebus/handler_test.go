package messagebus

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/Egor-Pomidor-pdf/db_project/common/bus"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/order"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/payment"
)

type capture struct {
	sent []kafka.Message
	err  error
}

func (w *capture) WriteMessages(_ context.Context, m ...kafka.Message) error {
	w.sent = append(w.sent, m...)
	return w.err
}

func TestOrders(t *testing.T) {
	id := uuid.New()
	data, _ := json.Marshal(order.OrderCreated{OrderId: id})
	msg := kafka.Message{Value: data, Headers: []kafka.Header{{Key: "event_type", Value: []byte("order.created")}}}
	for _, p := range []int{0, 90, 100} {
		w := new(capture)
		h := Orders(w, p)
		for range 2 {
			if err := h(t.Context(), msg); err != nil {
				t.Fatal(err)
			}
		}
		if len(w.sent) != 2 || string(w.sent[0].Value) != string(w.sent[1].Value) {
			t.Fatal("unstable result")
		}
		out := w.sent[0]
		var event payment.PaymentEvent
		if json.Unmarshal(out.Value, &event) != nil || event.OrderId != id || string(out.Key) != id.String() || bus.Kind(out) != "payment.order-operation" {
			t.Fatal(out)
		}
		if p == 0 && (event.Status.IsSuccess || event.Status.Reason == "") || p == 100 && !event.Status.IsSuccess {
			t.Fatal(event)
		}
	}
	w := new(capture)
	h := Orders(w, 90)
	if err := h(t.Context(), kafka.Message{}); err != nil {
		t.Fatal(err)
	}
	bad := msg
	bad.Value = []byte("{}")
	if h(t.Context(), bad) == nil || len(w.sent) != 0 {
		t.Fatal("published invalid event")
	}
	w.err = errors.New("write failed")
	if !errors.Is(h(t.Context(), msg), w.err) {
		t.Fatal("lost producer error")
	}
}
