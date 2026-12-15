// Package analytics publishes best-effort analytics without a database dependency.
package analytics

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/Egor-Pomidor-pdf/db_project/common/events/analytic"
	"github.com/Egor-Pomidor-pdf/db_project/common/kafkaconfig"
)

// Producer bounds memory even when all brokers are offline.
type Producer struct {
	mu           sync.RWMutex
	closed       bool
	queue        chan kafka.Message
	done         chan struct{}
	writer       *kafka.Writer
	closeTimeout time.Duration
	cancel       context.CancelFunc
}

func New(brokers []string, cfg kafkaconfig.Analytics) *Producer {
	return &Producer{
		queue:        make(chan kafka.Message, cfg.QueueSize),
		done:         make(chan struct{}),
		closeTimeout: cfg.CloseTimeout,
		writer: &kafka.Writer{
			Addr:                   kafka.TCP(brokers...),
			Topic:                  cfg.Topic,
			RequiredAcks:           kafka.RequiredAcks(cfg.RequiredAcks),
			AllowAutoTopicCreation: cfg.AutoCreate,
			MaxAttempts:            cfg.MaxAttempts,
			WriteTimeout:           cfg.WriteTimeout,
			ReadTimeout:            cfg.ReadTimeout,
			BatchTimeout:           cfg.BatchTimeout,
		},
	}
}

func (p *Producer) Start() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	go p.run(ctx)
}

func (p *Producer) run(ctx context.Context) {
	defer close(p.done)
	defer p.writer.Close()
	for msg := range p.queue {
		if ctx.Err() != nil {
			return
		}
		if err := p.writer.WriteMessages(ctx, msg); err != nil {
			slog.Warn("analytics publish failed", "error", err)
		}
	}
}

func (p *Producer) Publish(event analytic.AnalyticEvent) {
	data, err := json.Marshal(event)
	if err != nil {
		slog.Warn("analytics encode failed", "error", err)
		return
	}
	m := kafka.Message{Key: []byte(event.EventID.String()), Value: data, Headers: []kafka.Header{
		{Key: "event_id", Value: []byte(event.EventID.String())}, {Key: "event_type", Value: []byte(event.EventType)},
	}}
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.closed {
		return
	}
	select {
	case p.queue <- m:
	default:
		slog.Warn("analytics queue full", "event_id", event.EventID)
	}
}

// Close after the HTTP server and consumers have stopped producing.
func (p *Producer) Close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	close(p.queue)
	p.mu.Unlock()
	if p.cancel == nil {
		return
	}
	defer p.cancel()
	select {
	case <-p.done:
	case <-time.After(p.closeTimeout):
		slog.Warn("analytics shutdown timeout")
	}
}
