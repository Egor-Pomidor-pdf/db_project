package messagebus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/meindokuse/cloud-drive/common/bus"
	"github.com/meindokuse/cloud-drive/common/events/logistic"
	"github.com/meindokuse/cloud-drive/common/events/payment"
	"github.com/meindokuse/cloud-drive/common/kafkaconfig"
	"github.com/meindokuse/cloud-drive/order-service/config"
	app "github.com/meindokuse/cloud-drive/order-service/internal/application/service/order"
	"github.com/meindokuse/cloud-drive/order-service/internal/domain"
)

func decodePayment(m kafka.Message) (payment.PaymentEvent, error) {
	var event payment.PaymentEvent
	kind := bus.Kind(m)
	if kind != event.EventType() {
		return event, fmt.Errorf("unexpected event_type %q", kind)
	}
	var required struct{ Status struct{ IsSuccess *bool } }
	if err := json.Unmarshal(m.Value, &required); err != nil {
		return event, err
	}
	if required.Status.IsSuccess == nil {
		return event, errors.New("missing Status.IsSuccess")
	}
	if err := json.Unmarshal(m.Value, &event); err != nil {
		return event, err
	}
	if event.OrderId == uuid.Nil {
		return event, errors.New("missing OrderId")
	}
	return event, nil
}

func Payments(orders *app.Service, payment config.PaymentConfig, retry kafkaconfig.Consumer) bus.Handler {
	return func(ctx context.Context, m kafka.Message) error {
		event, err := decodePayment(m)
		if err != nil {
			return bus.Reject(err)
		}
		d := app.Delivery{Group: payment.Group, Topic: m.Topic, Partition: m.Partition, Offset: m.Offset}
		delay := retry.InitialBackoff
		for attempt := 1; attempt <= payment.LookupAttempts; attempt++ {
			err = orders.ApplyPayment(ctx, d, event.OrderId, event.Status.IsSuccess)
			if !errors.Is(err, domain.ErrNotFound) || attempt == payment.LookupAttempts {
				break
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
				delay = min(delay*2, retry.MaxBackoff)
			}
		}
		if errors.Is(err, domain.ErrCancelledPayment) || errors.Is(err, domain.ErrNotFound) {
			return bus.Reject(err)
		}
		return err
	}
}

func Shipments(orders *app.Service) bus.Handler {
	return func(ctx context.Context, m kafka.Message) error {
		var e logistic.Transition
		if json.Unmarshal(m.Value, &e) != nil || !e.Valid() || e.To == logistic.Delivered {
			return bus.Reject(domain.ErrInvalid)
		}
		kind := logistic.StatusChanged
		if e.Version == 1 {
			kind = logistic.ShipmentCreated
		}
		if bus.Kind(m) != kind {
			return bus.Reject(domain.ErrInvalid)
		}
		err := orders.ApplyShipment(ctx, e)
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrConflict) {
			return bus.Reject(err)
		}
		return err
	}
}
