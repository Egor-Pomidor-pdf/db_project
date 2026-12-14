package subscriber

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/meindokuse/cloud-drive/analytic-service/config"
	"github.com/meindokuse/cloud-drive/analytic-service/internal/application/service/analytic/ingest_event"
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
	if batcher.Size <= 0 {
		batcher.Size = 500
	}
	if batcher.FlushInterval <= 0 {
		batcher.FlushInterval = 5 * time.Second
	}
	return &Consumer{
		kafkaConfig: cfg, ingester: ingester, batcher: batcher,
	}
}

// A group joining before topic creation can receive an empty assignment.
// Wait for metadata before joining, even when the producer starts later.
func (c *Consumer) waitForTopic(ctx context.Context) bool {
	cfg := c.kafkaConfig
	for ctx.Err() == nil {
		for _, broker := range cfg.Brokers {
			timeout, cancel := context.WithTimeout(ctx, 3*time.Second)
			partitions, err := kafka.LookupPartitions(timeout, "tcp", broker, cfg.Topic)
			cancel()
			if err == nil && len(partitions) > 0 {
				return true
			}
			if ctx.Err() != nil {
				return false
			}
			slog.WarnContext(ctx, "waiting for Kafka topic", "topic", cfg.Topic, "broker", broker, "error", err)
		}
		wait(ctx)
	}
	return false
}

func (c *Consumer) Start(ctx context.Context) {
	if !c.waitForTopic(ctx) {
		return
	}
	cfg := c.kafkaConfig
	c.reader = kafka.NewReader(kafka.ReaderConfig{
		Brokers: cfg.Brokers, Topic: cfg.Topic, GroupID: cfg.GroupID,
		StartOffset: kafka.FirstOffset, MaxWait: cfg.MaxWait, CommitInterval: 0,
		WatchPartitionChanges: true,
	})
	slog.InfoContext(ctx, "analytics consumer started", "topic", cfg.Topic, "group", cfg.GroupID)
	defer c.reader.Close()
	for ctx.Err() == nil {
		messages, err := c.fetch(ctx)
		if err != nil && ctx.Err() == nil {
			slog.WarnContext(ctx, "Kafka fetch failed", "error", err)
			if len(messages) == 0 {
				wait(ctx)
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
			wait(ctx)
			continue
		}
		break
	}
	for ctx.Err() == nil {
		if err := c.reader.CommitMessages(ctx, messages...); err != nil {
			slog.ErrorContext(ctx, "Kafka commit failed", "error", err)
			wait(ctx)
			continue
		}
		return
	}
}

func wait(ctx context.Context) {
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
	}
}
