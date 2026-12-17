package messagebus

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/Egor-Pomidor-pdf/db_project/common/bus"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/order"
	"github.com/Egor-Pomidor-pdf/db_project/payment-mock/internal/application"
)

type Writer interface {
	WriteMessages(context.Context, ...kafka.Message) error
}

func Orders(out Writer, percent int) bus.Handler {
	return func(ctx context.Context, m kafka.Message) error {
		var created order.OrderCreated
		if bus.Kind(m) != created.EventType() {
			return nil
		}
		if err := json.Unmarshal(m.Value, &created); err != nil {
			return bus.Reject(err)
		}
		if created.OrderId == uuid.Nil {
			return bus.Reject(errors.New("missing OrderId"))
		}
		result := application.Decide(created.OrderId, percent)
		data, err := json.Marshal(result)
		if err != nil {
			return err
		}
		id := created.OrderId.String()
		err = out.WriteMessages(ctx, kafka.Message{
			Key: []byte(id), Value: data,
			Headers: []kafka.Header{
				{Key: "event_type", Value: []byte(result.EventType())},
				{Key: "event_id", Value: []byte("payment-mock:" + id)},
				{Key: "schema_version", Value: []byte("1")},
			},
		})
		if err == nil {
			slog.Info("payment result published", "order_id", id, "success", result.Status.IsSuccess)
		}
		return err
	}
}
