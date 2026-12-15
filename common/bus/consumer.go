// Package bus provides keyed, at-least-once delivery with per-partition watermarks.
package bus

import (
	"context"
	"log/slog"

	"github.com/segmentio/kafka-go"

	"github.com/Egor-Pomidor-pdf/db_project/common/kafkaconfig"
)

type Handler func(context.Context, kafka.Message) error

type deadLetterWriter interface {
	WriteMessages(context.Context, ...kafka.Message) error
	Close() error
}

type Consumer struct {
	brokers []string
	cfg     kafkaconfig.Consumer
	sub     kafkaconfig.Subscription
	handle  Handler
	key     func(kafka.Message) []byte
	dlq     deadLetterWriter
}

func NewConsumer(brokers []string, cfg kafkaconfig.Consumer, sub kafkaconfig.Subscription, handle Handler) *Consumer {
	return &Consumer{
		brokers: brokers, cfg: cfg, sub: sub, handle: handle,
		key: func(m kafka.Message) []byte { return m.Key },
		dlq: &kafka.Writer{
			Addr: kafka.TCP(brokers...), Topic: sub.DLQ,
			RequiredAcks:           kafka.RequiredAcks(cfg.DLQRequiredAcks),
			AllowAutoTopicCreation: cfg.AutoCreateDLQ,
			MaxAttempts:            cfg.MaxDLQRetries,
			BatchSize:              1,
		},
	}
}

// WithKey selects a business key for subscriptions without a stable Kafka key.
// Configure it before Run.
func (c *Consumer) WithKey(key func(kafka.Message) []byte) *Consumer {
	c.key = key
	return c
}

func (c *Consumer) Run(ctx context.Context) {
	defer c.dlq.Close()
	if !waitForTopic(ctx, c.brokers, c.cfg.Reader, c.sub.Topic) {
		return
	}
	group, err := kafka.NewConsumerGroup(kafka.ConsumerGroupConfig{
		Brokers: c.brokers, ID: c.sub.Group, Topics: []string{c.sub.Topic},
		WatchPartitionChanges: c.cfg.WatchPartitions, StartOffset: kafka.FirstOffset,
		JoinGroupBackoff: c.cfg.RetryDelay,
	})
	if err != nil {
		slog.Error("create Kafka group", "group", c.sub.Group, "error", err)
		return
	}
	defer group.Close()
	for ctx.Err() == nil {
		gen, err := group.Next(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("join Kafka group", "group", c.sub.Group, "error", err)
			wait(ctx, c.cfg.RetryDelay)
			continue
		}
		c.startGeneration(gen)
	}
}

// Generation.Start cancels and joins all readers and workers before reassigning
// partitions. No queued task or watermark survives a rebalance.
func (c *Consumer) startGeneration(gen *kafka.Generation) {
	topic := c.sub.Topic
	assignments := gen.Assignments[topic]
	if len(assignments) == 0 {
		return
	}
	slog.Info("Kafka partitions assigned", "topic", topic, "group", c.sub.Group,
		"generation", gen.ID, "partitions", len(assignments), "workers", c.cfg.WorkersCount)
	workers := make([]chan task, c.cfg.WorkersCount)
	for i := range workers {
		queue := make(chan task, c.cfg.WorkerQueueSize)
		workers[i] = queue
		gen.Start(func(ctx context.Context) { c.worker(ctx, queue) })
	}
	for _, assignment := range assignments {
		messages := make(chan kafka.Message)
		gen.Start(func(ctx context.Context) { c.fetch(ctx, assignment, messages) })
		gen.Start(func(ctx context.Context) {
			c.dispatch(ctx, messages, workers, func(next int64) error {
				return gen.CommitOffsets(map[string]map[int]int64{topic: {assignment.ID: next}})
			})
		})
	}
}

func (c *Consumer) fetch(ctx context.Context, assignment kafka.PartitionAssignment, messages chan<- kafka.Message) {
	// Group membership and commits belong to the generation, not this partition reader.
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: c.brokers, Topic: c.sub.Topic, Partition: assignment.ID, MaxWait: c.cfg.MaxWait,
	})
	defer r.Close()
	if err := r.SetOffset(assignment.Offset); err != nil {
		slog.Error("set Kafka offset", "partition", assignment.ID, "error", err)
		return
	}
	for ctx.Err() == nil {
		m, err := r.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("fetch failed", "topic", c.sub.Topic, "partition", assignment.ID, "error", err)
			wait(ctx, c.cfg.RetryDelay)
			continue
		}
		select {
		case messages <- m:
		case <-ctx.Done():
			return
		}
	}
}
