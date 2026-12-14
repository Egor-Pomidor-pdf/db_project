// Package bus provides sequential at-least-once delivery with a dead-letter topic.
package bus

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/meindokuse/cloud-drive/common/kafkaconfig"
)

type Handler func(context.Context, kafka.Message) error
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

type Consumer struct {
	brokers []string
	cfg     kafkaconfig.Consumer
	sub     kafkaconfig.Subscription
	handle  Handler
	dlq     *kafka.Writer
}

func NewConsumer(brokers []string, cfg kafkaconfig.Consumer, sub kafkaconfig.Subscription, handle Handler) *Consumer {
	return &Consumer{
		brokers: brokers, cfg: cfg, sub: sub, handle: handle,
		dlq: &kafka.Writer{
			Addr: kafka.TCP(brokers...), Topic: sub.DLQ,
			RequiredAcks:           kafka.RequiredAcks(cfg.DLQRequiredAcks),
			AllowAutoTopicCreation: cfg.AutoCreateDLQ,
		},
	}
}

func (c *Consumer) Run(ctx context.Context) {
	defer c.dlq.Close()
	r := OpenReader(ctx, c.brokers, c.cfg.Reader, c.sub.Topic, c.sub.Group)
	if r == nil {
		return
	}
	defer r.Close()
	for ctx.Err() == nil {
		m, err := r.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("fetch failed", "topic", c.sub.Topic, "error", err)
			wait(ctx, c.cfg.RetryDelay)
			continue
		}
		c.process(ctx, m)
		for ctx.Err() == nil {
			if err = r.CommitMessages(ctx, m); err == nil {
				break
			}
			slog.Warn("commit failed", "error", err)
			wait(ctx, c.cfg.RetryDelay)
		}
	}
}

func (c *Consumer) process(ctx context.Context, m kafka.Message) {
	for delay := c.cfg.InitialBackoff; ctx.Err() == nil; delay = min(delay*2, c.cfg.MaxBackoff) {
		err := c.handle(ctx, m)
		if err == nil {
			return
		}
		var bad invalid
		if errors.As(err, &bad) {
			c.reject(ctx, m, err)
			return
		}
		slog.Warn("retrying event", "topic", c.sub.Topic, "offset", m.Offset, "error", err)
		wait(ctx, delay)
	}
}

// Retry until Kafka confirms the DLQ write or the consumer stops without committing.
func (c *Consumer) reject(ctx context.Context, m kafka.Message, reason error) {
	failed := kafka.Message{Key: m.Key, Value: m.Value, Headers: append([]kafka.Header(nil), m.Headers...)}
	failed.Headers = append(failed.Headers,
		kafka.Header{Key: "source_topic", Value: []byte(c.sub.Topic)},
		kafka.Header{Key: "source_partition", Value: []byte(strconv.Itoa(m.Partition))},
		kafka.Header{Key: "source_offset", Value: []byte(strconv.FormatInt(m.Offset, 10))},
		kafka.Header{Key: "error", Value: []byte(reason.Error())},
	)
	slog.Warn("sending rejected event to DLQ", "topic", c.sub.Topic, "offset", m.Offset, "error", reason)
	for ctx.Err() == nil {
		err := c.dlq.WriteMessages(ctx, failed)
		if err == nil {
			return
		}
		slog.Error("DLQ write failed", "error", err)
		wait(ctx, c.cfg.RetryDelay)
	}
}

// OpenReader waits for topic metadata before joining the group. It returns nil on cancellation.
func OpenReader(ctx context.Context, brokers []string, cfg kafkaconfig.Reader, topic, group string) *kafka.Reader {
	for ctx.Err() == nil {
		for _, broker := range brokers {
			lookup, cancel := context.WithTimeout(ctx, cfg.LookupTimeout)
			parts, err := kafka.LookupPartitions(lookup, "tcp", broker, topic)
			cancel()
			if ctx.Err() != nil {
				return nil
			}
			if err == nil && len(parts) > 0 {
				return kafka.NewReader(kafka.ReaderConfig{
					Brokers: brokers, Topic: topic, GroupID: group, WatchPartitionChanges: cfg.WatchPartitions,
					StartOffset: kafka.FirstOffset, MaxWait: cfg.MaxWait, CommitInterval: 0,
				})
			}
		}
		wait(ctx, cfg.RetryDelay)
	}
	return nil
}

func wait(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
