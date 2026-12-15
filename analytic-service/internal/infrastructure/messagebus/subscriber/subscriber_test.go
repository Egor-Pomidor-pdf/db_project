package subscriber

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/application/service/analytic/ingest_event"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/analytic"
)

type pipeline struct {
	reader
	t       *testing.T
	calls   []string
	commits int
	writes  int
}

func (p *pipeline) CommitMessages(_ context.Context, msgs ...kafka.Message) error {
	p.calls = append(p.calls, "commit")
	p.commits++
	if len(msgs) != 2 || msgs[1].Offset != 10 {
		p.t.Fatal("expected both offsets")
	}
	if p.commits == 1 {
		return errors.New("broker unavailable")
	}
	return nil
}

func (p *pipeline) ExecuteBatch(_ context.Context, b ingest_event.Batch) error {
	p.calls = append(p.calls, "insert")
	p.writes++
	if len(b.Registrations) != 1 || len(b.Orders) != 0 {
		p.t.Fatal("expected only the valid registration")
	}
	if p.writes == 1 {
		return errors.New("ClickHouse unavailable")
	}
	return nil
}

func TestRetriesWriteBeforeCommittingOffsets(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &pipeline{t: t}
		c := Consumer{reader: p, ingester: p}
		c.kafkaConfig.RetryDelay = 300 * time.Millisecond
		start := time.Now()
		value, err := json.Marshal(analytic.NewUserRegistered(uuid.New(), time.Now()))
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		c.process(ctx, []kafka.Message{{Offset: 9, Value: []byte("{")}, {Offset: 10, Value: value}})
		if time.Since(start) != 2*c.kafkaConfig.RetryDelay {
			t.Fatal("unexpected Kafka retry delay")
		}
		if !slices.Equal(p.calls, []string{"insert", "insert", "commit", "commit"}) {
			t.Fatalf("calls = %v", p.calls)
		}
	})
}

type messageSource struct {
	reader
	remaining int
}

func (s *messageSource) FetchMessage(ctx context.Context) (kafka.Message, error) {
	if s.remaining == 0 {
		<-ctx.Done()
		return kafka.Message{}, ctx.Err()
	}
	s.remaining--
	return kafka.Message{}, nil
}

func TestFetchFlushesOnSizeOrDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		src := &messageSource{remaining: 3}
		c := Consumer{reader: src}
		c.batcher.Size = 2
		c.batcher.FlushInterval = time.Second
		start := time.Now()
		full, err := c.fetch(t.Context())
		if err != nil || len(full) != 2 || time.Since(start) != 0 {
			t.Fatalf("full batch: len=%d elapsed=%v err=%v", len(full), time.Since(start), err)
		}
		partial, err := c.fetch(t.Context())
		if err != nil || len(partial) != 1 || time.Since(start) != time.Second {
			t.Fatalf("partial batch: len=%d elapsed=%v err=%v", len(partial), time.Since(start), err)
		}
	})
}
