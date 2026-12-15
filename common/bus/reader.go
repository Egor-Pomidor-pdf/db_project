package bus

import (
	"context"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/Egor-Pomidor-pdf/db_project/common/kafkaconfig"
)

// OpenReader opens a group reader for synchronous batch consumers such as Analytics.
func OpenReader(ctx context.Context, brokers []string, cfg kafkaconfig.Reader, topic, group string) *kafka.Reader {
	if !waitForTopic(ctx, brokers, cfg, topic) {
		return nil
	}
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers, Topic: topic, GroupID: group, WatchPartitionChanges: cfg.WatchPartitions,
		StartOffset: kafka.FirstOffset, MaxWait: cfg.MaxWait, CommitInterval: 0,
	})
}

func waitForTopic(ctx context.Context, brokers []string, cfg kafkaconfig.Reader, topic string) bool {
	for ctx.Err() == nil {
		for _, broker := range brokers {
			lookup, cancel := context.WithTimeout(ctx, cfg.LookupTimeout)
			parts, err := kafka.LookupPartitions(lookup, "tcp", broker, topic)
			cancel()
			if ctx.Err() != nil {
				return false
			}
			if err == nil && len(parts) > 0 {
				return true
			}
		}
		wait(ctx, cfg.RetryDelay)
	}
	return false
}

func wait(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
