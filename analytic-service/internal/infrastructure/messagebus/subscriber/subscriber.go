package subscriber

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/config"
	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/application/service/analytic/ingest_event"
	"github.com/Egor-Pomidor-pdf/db_project/common/bus"
)

type reader interface {
	FetchMessage(context.Context) (kafka.Message, error)
	CommitMessages(context.Context, ...kafka.Message) error
	Close() error
}

type EventIngester interface {
	ExecuteBatch(context.Context, ingest_event.Batch) error
}

type Consumer struct {
	reader      reader
	kafkaConfig config.KafkaConfig
	ingester    EventIngester
	batcher     config.BatcherConfig
}

func NewConsumer(cfg config.KafkaConfig, batcher config.BatcherConfig, ingester EventIngester) *Consumer {
	return &Consumer{
		kafkaConfig: cfg, ingester: ingester, batcher: batcher,
	}
}

func (c *Consumer) Start(ctx context.Context) {
	cfg := c.kafkaConfig
	r := bus.OpenReader(ctx, cfg.Brokers, cfg.Reader, cfg.Topic, cfg.GroupID)
	if r == nil {
		return
	}
	c.reader = r
	slog.InfoContext(ctx, "analytics consumer started", "topic", cfg.Topic, "group", cfg.GroupID)
	defer c.reader.Close()
	for ctx.Err() == nil {
		messages, err := c.fetch(ctx)
		if err != nil && ctx.Err() == nil {
			slog.WarnContext(ctx, "Kafka fetch failed", "error", err)
			if len(messages) == 0 {
				c.wait(ctx)
				continue
			}
		}
		if ctx.Err() != nil {
			return
		}
		c.process(ctx, messages)
	}
}

// Start the flush timer on the first message. Keep partial batches on fetch errors.
func (c *Consumer) fetch(ctx context.Context) ([]kafka.Message, error) {
	first, err := c.reader.FetchMessage(ctx)
	if err != nil {
		return nil, err
	}
	messages := []kafka.Message{first}
	window, cancel := context.WithTimeout(ctx, c.batcher.FlushInterval)
	defer cancel()
	for len(messages) < c.batcher.Size && window.Err() == nil {
		msg, err := c.reader.FetchMessage(window)
		if errors.Is(err, context.DeadlineExceeded) {
			break
		}
		if err != nil {
			return messages, err
		}
		messages = append(messages, msg)
	}
	return messages, nil
}

// Kafka commits the highest offset per partition. Never advance past a failed write.
func (c *Consumer) process(ctx context.Context, messages []kafka.Message) {
	var batch ingest_event.Batch
	for _, msg := range messages {
		var event ingest_event.Input
		err := json.Unmarshal(msg.Value, &event)
		if err == nil {
			err = batch.Add(event)
		}
		if err != nil {
			slog.WarnContext(ctx, "skipping invalid analytics message", "partition", msg.Partition, "offset", msg.Offset, "error", err)
		}
	}
	for ctx.Err() == nil {
		if err := c.ingester.ExecuteBatch(ctx, batch); err != nil {
			slog.ErrorContext(ctx, "analytics insert failed", "error", err)
			c.wait(ctx)
			continue
		}
		break
	}
	for ctx.Err() == nil {
		if err := c.reader.CommitMessages(ctx, messages...); err != nil {
			slog.ErrorContext(ctx, "Kafka commit failed", "error", err)
			c.wait(ctx)
			continue
		}
		return
	}
}

func (c *Consumer) wait(ctx context.Context) {
	select {
	case <-ctx.Done():
	case <-time.After(c.kafkaConfig.RetryDelay):
	}
}
