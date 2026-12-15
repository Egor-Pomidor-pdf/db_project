package bus

import (
	"context"
	"errors"
	"log/slog"
	"strconv"

	"github.com/segmentio/kafka-go"
)

type invalid struct{ error }

func Reject(err error) error { return invalid{err} }

func Kind(m kafka.Message) string {
	for _, h := range m.Headers {
		if h.Key == "event_type" {
			return string(h.Value)
		}
	}
	return ""
}

func (c *Consumer) worker(ctx context.Context, queue <-chan task) {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case job := <-queue:
			if !c.process(ctx, job.msg) {
				return
			}
			select {
			case job.done <- job.msg.Offset:
			case <-ctx.Done():
				return
			}
		}
	}
}

func (c *Consumer) process(ctx context.Context, m kafka.Message) bool {
	delay := c.cfg.InitialBackoff
	for attempt := 1; ctx.Err() == nil; attempt++ {
		err := c.handle(ctx, m)
		if ctx.Err() != nil {
			return false
		}
		if err == nil {
			return true
		}
		var bad invalid
		if errors.As(err, &bad) || attempt >= c.cfg.MaxRetries {
			return c.reject(ctx, m, err)
		}
		slog.Warn("retrying event", "topic", c.sub.Topic, "partition", m.Partition, "offset", m.Offset, "attempt", attempt, "error", err)
		wait(ctx, delay)
		delay = min(delay*2, c.cfg.MaxBackoff)
	}
	return false
}

// Each writer call has a bounded retry budget. Keep the offset pending until
// the broker acknowledges the DLQ write or the generation ends.
func (c *Consumer) reject(ctx context.Context, m kafka.Message, reason error) bool {
	failed := kafka.Message{Key: m.Key, Value: m.Value, Headers: append([]kafka.Header(nil), m.Headers...)}
	failed.Headers = append(failed.Headers,
		kafka.Header{Key: "source_topic", Value: []byte(c.sub.Topic)},
		kafka.Header{Key: "source_partition", Value: []byte(strconv.Itoa(m.Partition))},
		kafka.Header{Key: "source_offset", Value: []byte(strconv.FormatInt(m.Offset, 10))},
		kafka.Header{Key: "error", Value: []byte(reason.Error())},
	)
	slog.Warn("sending rejected event to DLQ", "topic", c.sub.Topic, "partition", m.Partition, "offset", m.Offset, "error", reason)
	for ctx.Err() == nil {
		err := c.dlq.WriteMessages(ctx, failed)
		if err == nil {
			return true
		}
		slog.Error("DLQ write failed", "topic", c.sub.DLQ, "error", err)
		wait(ctx, c.cfg.RetryDelay)
	}
	return false
}
