package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestKafkaOverrides(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom.yaml")
	if err := os.WriteFile(path, []byte(`kafka:
  outbox:
    batchSize: 5
    flushInterval: 750ms
  consumer:
    watchPartitions: false
    workersCount: 6
    workerQueueSize: 7
    maxInFlight: 42
  payments:
    topic: original
`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CONFIG_PATH", path)
	t.Setenv("LOGISTICS_INTERNAL_KEY", "test")
	t.Setenv("WAREHOUSE_ID", "10000000-0000-4000-8000-000000000003")
	t.Setenv("KAFKA_BROKERS", "one:9092,two:9092")
	t.Setenv("OUTBOX_BATCH_SIZE", "9")
	t.Setenv("KAFKA_WORKERS_COUNT", "5")
	t.Setenv("KAFKA_MAX_RETRIES", "8")
	t.Setenv("KAFKA_MAX_DLQ_RETRIES", "4")
	t.Setenv("PAYMENT_TOPIC", "payment.test")
	t.Setenv("PAYMENT_LOOKUP_ATTEMPTS", "4")
	t.Setenv("LOGISTICS_GROUP", "shipment-test")
	t.Setenv("LOGISTICS_DLQ", "shipment.dead")
	t.Setenv("ANALYTICS_QUEUE_SIZE", "21")
	t.Setenv("ANALYTICS_AUTO_CREATE", "false")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	k := cfg.Kafka
	if cfg.WarehouseID.String() != os.Getenv("WAREHOUSE_ID") || !slices.Equal(k.Brokers, []string{"one:9092", "two:9092"}) {
		t.Fatal("environment overrides missing")
	}
	if k.Outbox.BatchSize != 9 || k.Outbox.FlushInterval != 750*time.Millisecond || k.Consumer.WatchPartitions {
		t.Fatalf("incorrect YAML/env merge: %+v", k)
	}
	if k.Consumer.WorkersCount != 5 || k.Consumer.WorkerQueueSize != 7 || k.Consumer.MaxInFlight != 42 ||
		k.Consumer.MaxRetries != 8 || k.Consumer.MaxDLQRetries != 4 {
		t.Fatalf("unexpected consumer config: %+v", k.Consumer)
	}
	if k.Payments.Topic != "payment.test" || k.Payments.DLQ != "payment.test.dlq" || k.Payments.LookupAttempts != 4 || k.Logistics.Group != "shipment-test" || k.Logistics.DLQ != "shipment.dead" {
		t.Fatalf("unexpected subscriptions: %+v", k)
	}
	if k.Analytics.QueueSize != 21 || k.Analytics.AutoCreate {
		t.Fatal("analytics overrides missing")
	}
}

func TestRejectInvalidSettings(t *testing.T) {
	t.Setenv("LOGISTICS_INTERNAL_KEY", "test")
	for key, value := range map[string]string{
		"OUTBOX_REQUIRED_ACKS": "0", "OUTBOX_BATCH_SIZE": "0", "OUTBOX_MAX_OPEN_REQUESTS": "2",
		"KAFKA_WORKERS_COUNT": "0", "KAFKA_WORKER_QUEUE_SIZE": "-1", "KAFKA_MAX_IN_FLIGHT": "0",
		"KAFKA_MAX_RETRIES": "-1", "KAFKA_MAX_DLQ_RETRIES": "0",
		"KAFKA_MAX_WAIT": "-1s", "PAYMENT_DLQ": "payments.events", "ANALYTICS_QUEUE_SIZE": "0",
		"CONFIG_PATH": filepath.Join(t.TempDir(), "missing.yaml"),
	} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, value)
			if _, err := Load(); err == nil {
				t.Fatalf("accepted invalid %s", key)
			}
		})
	}
}
