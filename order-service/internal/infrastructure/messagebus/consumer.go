package messagebus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/meindokuse/cloud-drive/common/events/payment"
	app "github.com/meindokuse/cloud-drive/order-service/internal/application/service/order"
	"github.com/meindokuse/cloud-drive/order-service/internal/domain"
)

func decodePayment(m kafka.Message) (payment.PaymentEvent, error) {
	var event payment.PaymentEvent
	var kind string
	for _, h := range m.Headers {
		if h.Key == "event_type" {
			kind = string(h.Value)
		}
	}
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

type Consumer struct {
	reader *kafka.Reader
	dlq    *kafka.Writer
	group  string
	orders *app.Service
}

func NewConsumer(brokers []string, topic, group, dlq string, orders *app.Service) *Consumer {
	return &Consumer{group: group, orders: orders,
		reader: kafka.NewReader(kafka.ReaderConfig{Brokers: brokers, Topic: topic, GroupID: group, WatchPartitionChanges: true, CommitInterval: 0, MaxWait: time.Second}),
		dlq:    &kafka.Writer{Addr: kafka.TCP(brokers...), Topic: dlq, RequiredAcks: kafka.RequireAll, AllowAutoTopicCreation: true},
	}
}

func (c *Consumer) Run(ctx context.Context) {
	defer c.reader.Close()
	defer c.dlq.Close()
	for ctx.Err() == nil {
		m, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() == nil {
				slog.Warn("payment fetch failed", "error", err)
				pause(ctx, time.Second)
			}
			continue
		}
		c.process(ctx, m)
		for ctx.Err() == nil {
			if err = c.reader.CommitMessages(ctx, m); err == nil {
				break
			}
			slog.Warn("payment offset commit failed", "error", err)
			pause(ctx, time.Second)
		}
	}
}

func (c *Consumer) process(ctx context.Context, m kafka.Message) {
	event, invalid := decodePayment(m)
	d := app.Delivery{Group: c.group, Topic: m.Topic, Partition: m.Partition, Offset: m.Offset}
	log := slog.With("order_id", event.OrderId, "topic", m.Topic, "partition", m.Partition, "offset", m.Offset)
	delay := 100 * time.Millisecond
	for attempt := 1; invalid == nil && ctx.Err() == nil; attempt++ {
		err := c.orders.ApplyPayment(ctx, d, event.OrderId, event.Status.IsSuccess)
		if err == nil {
			log.Info("payment result processed", "success", event.Status.IsSuccess, "reason", event.Status.Reason)
			return
		}
		if errors.Is(err, domain.ErrCancelledPayment) || (errors.Is(err, domain.ErrNotFound) && attempt >= 3) {
			invalid = err
			break
		}
		log.Warn("retrying payment", "error", err)
		pause(ctx, delay)
		delay = min(2*delay, 5*time.Second)
	}
	if invalid == nil {
		return
	}
	failed := kafka.Message{Key: m.Key, Value: m.Value, Headers: append([]kafka.Header(nil), m.Headers...)}
	failed.Headers = append(failed.Headers, kafka.Header{Key: "source_topic", Value: []byte(m.Topic)}, kafka.Header{Key: "source_partition", Value: []byte(strconv.Itoa(m.Partition))}, kafka.Header{Key: "source_offset", Value: []byte(strconv.FormatInt(m.Offset, 10))}, kafka.Header{Key: "error", Value: []byte(invalid.Error())})
	for ctx.Err() == nil {
		if err := c.dlq.WriteMessages(ctx, failed); err == nil {
			log.Warn("payment sent to DLQ", "error", invalid)
			return
		} else {
			log.Error("DLQ write failed", "error", err)
		}
		pause(ctx, time.Second)
	}
}

func pause(ctx context.Context, delay time.Duration) {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
	}
}
