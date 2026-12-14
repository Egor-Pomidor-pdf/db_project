package outbox

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/IBM/sarama"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RunPublisher routes committed outbox entries by event type and waits for broker acknowledgements.
func RunPublisher(ctx context.Context, pool *pgxpool.Pool, brokers []string, aggregate string, topics map[string]string) {
	cfg := sarama.NewConfig()
	cfg.Producer.Return.Successes = true
	cfg.Producer.RequiredAcks = sarama.WaitForAll
	cfg.Producer.Retry.Max = 1
	cfg.Metadata.Retry.Max = 1
	cfg.Net.DialTimeout = 2 * time.Second
	cfg.Net.WriteTimeout = 3 * time.Second
	cfg.Net.ReadTimeout = 3 * time.Second
	var producer sarama.SyncProducer
	defer func() {
		if producer != nil {
			producer.Close()
		}
	}()
	for ctx.Err() == nil {
		if producer == nil {
			var err error
			producer, err = sarama.NewSyncProducer(brokers, cfg)
			if err != nil {
				slog.Warn("outbox publisher unavailable", "error", err)
				pause(ctx, 2*time.Second)
				continue
			}
		}
		for n := 0; n < 32 && ctx.Err() == nil; n++ {
			limit, cancel := context.WithTimeout(ctx, 15*time.Second)
			sent, err := publishNext(limit, pool, func(e pending) error {
				topic := topics[e.Type]
				if topic == "" {
					return fmt.Errorf("no topic for event %q", e.Type)
				}
				eventID := e.EventID
				if eventID == "" {
					eventID = aggregate + ":" + strconv.FormatInt(e.ID, 10)
				}
				_, _, err := producer.SendMessage(&sarama.ProducerMessage{
					Topic: topic,
					Key:   sarama.StringEncoder(e.AggregateID.String()),
					Value: sarama.ByteEncoder(e.Payload),
					Headers: []sarama.RecordHeader{
						{Key: []byte("event_id"), Value: []byte(eventID)},
						{Key: []byte("event_type"), Value: []byte(e.Type)},
						{Key: []byte("aggregate_type"), Value: []byte(aggregate)},
					},
				})
				if err == nil {
					slog.Info("event acknowledged", "event_type", e.Type, "aggregate_id", e.AggregateID, "event_id", eventID, "outbox_age", time.Since(e.CreatedAt))
				}
				return err
			})
			cancel()
			if err != nil {
				slog.Warn("outbox publish failed", "error", err)
				break
			}
			if !sent {
				break
			}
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
