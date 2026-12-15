package config

import (
	"testing"
	"time"

	"github.com/Egor-Pomidor-pdf/db_project/common/configfile"
)

func TestAnalyticsTopicOverrides(t *testing.T) {
	t.Setenv("ANALYTIC_TOPIC", "compose.events")
	t.Setenv("KAFKA_ENABLED", "false")
	t.Setenv("KAFKA_RETRY_DELAY", "350ms")
	var c Config
	if err := configfile.Load(defaults, &c); err != nil {
		t.Fatal(err)
	}
	if c.Kafka.Topic != "compose.events" || c.Kafka.Enabled || c.Kafka.RetryDelay != 350*time.Millisecond {
		t.Fatalf("invalid consumer: %+v", c.Kafka)
	}
	t.Setenv("KAFKA_TOPIC", "cluster.events")
	if err := configfile.Load(defaults, &c); err != nil {
		t.Fatal(err)
	}
	if c.Kafka.Topic != "cluster.events" {
		t.Fatalf("unexpected topic: %s", c.Kafka.Topic)
	}
}
