package outbox

import (
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/IBM/sarama"
	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/common/kafkaconfig"
)

type sendFunc func([]*sarama.ProducerMessage) error

func (f sendFunc) SendMessages(msgs []*sarama.ProducerMessage) error { return f(msgs) }

func TestBatchAck(t *testing.T) {
	p := Publisher{Aggregate: "shipment", Topics: map[string]string{"scan": "events"}}
	key := uuid.New()
	batch := []pending{{ID: 1, Type: "scan", Key: key, EventID: "first"}, {ID: 2, Type: "scan", Key: key, EventID: "second"}}
	ids, err := p.send(sendFunc(func(m []*sarama.ProducerMessage) error {
		if len(m) != 2 || m[1].Key != sarama.StringEncoder(key.String()) || string(m[0].Headers[0].Value) != "first" {
			t.Fatalf("invalid batch: %+v", m)
		}
		return sarama.ProducerErrors{&sarama.ProducerError{Msg: m[1], Err: errors.New("timeout")}}
	}), batch)
	if err == nil || !slices.Equal(ids, []int64{1}) {
		t.Fatalf("acknowledged %v: %v", ids, err)
	}
	ids, err = p.send(sendFunc(func([]*sarama.ProducerMessage) error { return errors.New("broker offline") }), batch)
	if err == nil || len(ids) > 0 {
		t.Fatal("unconfirmed rows must remain pending")
	}
}

func TestFlushOnSizeOrTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := Publisher{Outbox: kafkaconfig.Outbox{BatchSize: 3, PollInterval: 50 * time.Millisecond, FlushInterval: 500 * time.Millisecond}}
		for _, n := range []int64{0, 1, 3} {
			start := time.Now()
			rows, err := p.collect(t.Context(), func(after int64, limit int) ([]pending, error) {
				if after >= n {
					return nil, nil
				}
				if int64(limit)+after != 3 {
					t.Fatal("invalid limit")
				}
				return []pending{{ID: after + 1}}, nil
			})
			want := map[int64]time.Duration{0: 0, 1: 500 * time.Millisecond, 3: 100 * time.Millisecond}[n]
			if err != nil || int64(len(rows)) != n || time.Since(start) != want {
				t.Fatalf("n=%d rows=%d elapsed=%v err=%v", n, len(rows), time.Since(start), err)
			}
		}
	})
}

func TestPublisherUsesServiceSettings(t *testing.T) {
	cfg := kafkaconfig.Outbox{
		BatchSize: 17, FlushInterval: 100 * time.Millisecond, PollInterval: 30 * time.Millisecond,
		PublishTimeout: 12 * time.Second, ReconnectDelay: time.Second, RetryDelay: time.Second,
		RequiredAcks: 1, MaxOpenRequests: 3, Retries: 7, MetadataRetries: 4,
		FlushFrequency: 15 * time.Millisecond, DialTimeout: time.Second,
		WriteTimeout: 2 * time.Second, ReadTimeout: 5 * time.Second,
	}
	p, err := NewPublisher(nil, []string{"localhost:9092"}, cfg, "order", map[string]string{"created": "test"})
	if err != nil {
		t.Fatal(err)
	}
	c := p.config
	if c.Producer.RequiredAcks != sarama.WaitForLocal || c.Producer.Idempotent || !c.Producer.Return.Successes ||
		c.Producer.Flush.Messages != cfg.BatchSize || c.Producer.Flush.Frequency != cfg.FlushFrequency ||
		c.Producer.Retry.Max != cfg.Retries || c.Metadata.Retry.Max != cfg.MetadataRetries ||
		c.Net.MaxOpenRequests != cfg.MaxOpenRequests || c.Net.DialTimeout != cfg.DialTimeout ||
		c.Net.ReadTimeout != cfg.ReadTimeout || c.Net.WriteTimeout != cfg.WriteTimeout {
		t.Fatal("publisher did not apply service settings")
	}
}
