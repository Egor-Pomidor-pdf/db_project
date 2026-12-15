package analytics

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/Egor-Pomidor-pdf/db_project/common/events/analytic"
	"github.com/Egor-Pomidor-pdf/db_project/common/kafkaconfig"
)

func TestPublishDoesNotBlockOnFullQueueOrShutdown(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	p := &Producer{queue: make(chan kafka.Message, 1), done: make(chan struct{}), cancel: func() {}}
	close(p.done)
	event := analytic.NewUserRegistered(uuid.New(), time.Now())
	done := make(chan struct{})
	go func() {
		p.Publish(event)
		p.Publish(event)
		p.Close()
		p.Publish(event)
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("publish blocked")
	}
	if len(p.queue) != 1 {
		t.Fatal("expected one buffered event")
	}
}

func TestProducerUsesSettingsBeforeStart(t *testing.T) {
	cfg := kafkaconfig.Analytics{
		Topic: "events.test", QueueSize: 7, RequiredAcks: 1,
		MaxAttempts: 5, WriteTimeout: 2 * time.Second, ReadTimeout: time.Second,
		BatchTimeout: 80 * time.Millisecond, CloseTimeout: time.Second,
	}
	p := New([]string{"localhost:9092"}, cfg)
	if p.cancel != nil {
		t.Fatal("constructor started a worker")
	}
	w := p.writer
	if cap(p.queue) != cfg.QueueSize || w.Topic != cfg.Topic || w.RequiredAcks != kafka.RequireOne ||
		w.MaxAttempts != cfg.MaxAttempts || w.ReadTimeout != cfg.ReadTimeout || w.WriteTimeout != cfg.WriteTimeout ||
		w.BatchTimeout != cfg.BatchTimeout || w.AllowAutoTopicCreation || p.closeTimeout != cfg.CloseTimeout {
		t.Fatal("producer did not apply service settings")
	}
	p.Start()
	p.Close()
	select {
	case <-p.done:
	default:
		t.Fatal("worker still running after close")
	}
}
