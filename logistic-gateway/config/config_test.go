package config

import (
	"testing"
	"time"
)

func TestFulfillmentConfig(t *testing.T) {
	t.Setenv("SCANNER_KEYS", `{"scanner":"20000000-0000-4000-8000-000000000001"}`)
	t.Setenv("LOGISTICS_INTERNAL_KEY", "test")
	t.Setenv("KAFKA_WORKER_QUEUE_SIZE", "2")
	t.Setenv("KAFKA_MAX_IN_FLIGHT", "24")
	t.Setenv("FULFILLMENT_TOPIC", "custom.orders")
	t.Setenv("FULFILLMENT_GROUP", "test-group")
	t.Setenv("OUTBOX_FLUSH_INTERVAL", "350ms")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c := cfg.Kafka.Consumer; c.WorkerQueueSize != 2 || c.MaxInFlight != 24 || c.WorkersCount != 16 || c.MaxRetries != 3 || c.MaxDLQRetries != 3 {
		t.Fatalf("unexpected consumer config: %+v", c)
	}
	sub := cfg.Kafka.Fulfillment
	if sub.Group != "test-group" || sub.DLQ != "custom.orders.dlq" || cfg.Kafka.Outbox.FlushInterval != 350*time.Millisecond {
		t.Fatalf("unexpected subscription: %+v", sub)
	}
	t.Setenv("LOGISTICS_INTERNAL_KEY", "scanner")
	if _, err = Load(); err == nil {
		t.Fatal("accepted scanner key as internal key")
	}
}
