package outbox

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/IBM/sarama"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Egor-Pomidor-pdf/db_project/common/kafkaconfig"
)

type Publisher struct {
	kafkaconfig.Outbox
	Aggregate string
	Topics    map[string]string
	pool      *pgxpool.Pool
	brokers   []string
	config    *sarama.Config
}

type sender interface {
	SendMessages([]*sarama.ProducerMessage) error
}

func NewPublisher(pool *pgxpool.Pool, brokers []string, settings kafkaconfig.Outbox, aggregate string, topics map[string]string) (*Publisher, error) {
	if err := settings.Validate(); err != nil {
		return nil, err
	}
	cfg := sarama.NewConfig()
	cfg.Producer.Return.Successes = true
	cfg.Producer.RequiredAcks = sarama.RequiredAcks(settings.RequiredAcks)
	cfg.Producer.Idempotent = settings.Idempotent
	cfg.Producer.Retry.Max = settings.Retries
	cfg.Producer.Flush.Frequency = settings.FlushFrequency
	cfg.Producer.Flush.Messages = settings.BatchSize
	cfg.Metadata.Retry.Max = settings.MetadataRetries
	cfg.Net.MaxOpenRequests = settings.MaxOpenRequests
	cfg.Net.DialTimeout = settings.DialTimeout
	cfg.Net.WriteTimeout = settings.WriteTimeout
	cfg.Net.ReadTimeout = settings.ReadTimeout
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("outbox producer: %w", err)
	}
	return &Publisher{Outbox: settings, Aggregate: aggregate, Topics: topics, pool: pool, brokers: brokers, config: cfg}, nil
}

func (p *Publisher) Run(ctx context.Context) {
	var producer sarama.SyncProducer
	defer func() {
		if producer != nil {
			producer.Close()
		}
	}()
	for ctx.Err() == nil {
		if producer == nil {
			var err error
			producer, err = sarama.NewSyncProducer(p.brokers, p.config)
			if err != nil {
				slog.Warn("outbox publisher unavailable", "error", err)
				pause(ctx, p.ReconnectDelay)
				continue
			}
		}
		limit, cancel := context.WithTimeout(ctx, p.FlushInterval+p.PublishTimeout)
		n, err := p.publishBatch(limit, p.pool, producer)
		cancel()
		switch {
		case err != nil:
			slog.Warn("outbox publish failed", "confirmed", n, "error", err)
			producer.Close()
			producer = nil
			pause(ctx, p.RetryDelay)
		case n == 0:
			pause(ctx, p.PollInterval)
		default:
			slog.Debug("outbox batch acknowledged", "count", n)
		}
	}
}

func (p Publisher) send(producer sender, batch []pending) ([]int64, error) {
	msgs := make([]*sarama.ProducerMessage, len(batch))
	for i, e := range batch {
		topic := p.Topics[e.Type]
		if topic == "" {
			return nil, fmt.Errorf("no topic for event %q", e.Type)
		}
		id := e.EventID
		if id == "" {
			id = p.Aggregate + ":" + strconv.FormatInt(e.ID, 10)
		}
		msgs[i] = &sarama.ProducerMessage{Topic: topic, Key: sarama.StringEncoder(e.Key.String()), Value: sarama.ByteEncoder(e.Payload),
			Headers: []sarama.RecordHeader{
				{Key: []byte("event_id"), Value: []byte(id)},
				{Key: []byte("event_type"), Value: []byte(e.Type)},
				{Key: []byte("aggregate_type"), Value: []byte(p.Aggregate)},
				{Key: []byte("schema_version"), Value: []byte("1")},
			}}
	}
	err := producer.SendMessages(msgs)
	var failures sarama.ProducerErrors
	if err != nil && !errors.As(err, &failures) {
		return nil, err
	}
	failed := make(map[*sarama.ProducerMessage]bool, len(failures))
	for _, f := range failures {
		failed[f.Msg] = true
	}
	var ids []int64
	for i, m := range msgs {
		if !failed[m] {
			ids = append(ids, batch[i].ID)
		}
	}
	return ids, err
}

func pause(ctx context.Context, delay time.Duration) {
	select {
	case <-time.After(delay):
	case <-ctx.Done():
	}
}
