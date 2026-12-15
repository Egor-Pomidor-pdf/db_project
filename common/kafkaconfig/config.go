// Package kafkaconfig defines Kafka settings shared by service configuration files.
package kafkaconfig

import (
	"errors"
	"net"
	"strconv"
	"strings"
	"time"
)

type Connection struct {
	Brokers []string `yaml:"brokers" env:"KAFKA_BROKERS" env-separator:","`
}

func (c Connection) Validate() error {
	if len(c.Brokers) == 0 {
		return errors.New("kafka.brokers is required")
	}
	for _, addr := range c.Brokers {
		host, port, err := net.SplitHostPort(addr)
		n, parseErr := strconv.ParseUint(port, 10, 16)
		if err != nil || host == "" || parseErr != nil || n == 0 {
			return errors.New("kafka.brokers must contain host:port addresses")
		}
	}
	return nil
}

// Outbox controls the database batch and the Sarama producer separately.
type Outbox struct {
	BatchSize       int           `yaml:"batchSize" env:"OUTBOX_BATCH_SIZE"`
	FlushInterval   time.Duration `yaml:"flushInterval" env:"OUTBOX_FLUSH_INTERVAL"`
	PollInterval    time.Duration `yaml:"pollInterval" env:"OUTBOX_POLL_INTERVAL"`
	PublishTimeout  time.Duration `yaml:"publishTimeout" env:"OUTBOX_PUBLISH_TIMEOUT"`
	ReconnectDelay  time.Duration `yaml:"reconnectDelay" env:"OUTBOX_RECONNECT_DELAY"`
	RetryDelay      time.Duration `yaml:"retryDelay" env:"OUTBOX_RETRY_DELAY"`
	RequiredAcks    int16         `yaml:"requiredAcks" env:"OUTBOX_REQUIRED_ACKS"`
	Idempotent      bool          `yaml:"idempotent" env:"OUTBOX_IDEMPOTENT"`
	MaxOpenRequests int           `yaml:"maxOpenRequests" env:"OUTBOX_MAX_OPEN_REQUESTS"`
	Retries         int           `yaml:"retries" env:"OUTBOX_RETRIES"`
	MetadataRetries int           `yaml:"metadataRetries" env:"OUTBOX_METADATA_RETRIES"`
	FlushFrequency  time.Duration `yaml:"flushFrequency" env:"OUTBOX_FLUSH_FREQUENCY"`
	DialTimeout     time.Duration `yaml:"dialTimeout" env:"OUTBOX_DIAL_TIMEOUT"`
	WriteTimeout    time.Duration `yaml:"writeTimeout" env:"OUTBOX_WRITE_TIMEOUT"`
	ReadTimeout     time.Duration `yaml:"readTimeout" env:"OUTBOX_READ_TIMEOUT"`
}

func (c Outbox) Validate() error {
	if c.BatchSize <= 0 || c.FlushInterval <= 0 || c.PollInterval <= 0 ||
		c.PublishTimeout <= 0 || c.ReconnectDelay <= 0 || c.RetryDelay <= 0 || c.FlushFrequency <= 0 {
		return errors.New("kafka.outbox batch size and durations must be positive")
	}
	if c.RequiredAcks != 1 && c.RequiredAcks != -1 {
		return errors.New("kafka.outbox requires broker acknowledgements (1 or -1)")
	}
	if c.Idempotent && (c.RequiredAcks != -1 || c.MaxOpenRequests != 1 || c.Retries < 1) {
		return errors.New("idempotent outbox requires requiredAcks=-1, maxOpenRequests=1 and retries>=1")
	}
	if c.MaxOpenRequests <= 0 || c.Retries < 0 || c.MetadataRetries < 0 ||
		c.DialTimeout <= 0 || c.WriteTimeout <= 0 || c.ReadTimeout <= 0 {
		return errors.New("invalid kafka.outbox producer settings")
	}
	return nil
}

type Analytics struct {
	Topic        string        `yaml:"topic" env:"ANALYTIC_TOPIC"`
	QueueSize    int           `yaml:"queueSize" env:"ANALYTICS_QUEUE_SIZE"`
	RequiredAcks int           `yaml:"requiredAcks" env:"ANALYTICS_REQUIRED_ACKS"`
	AutoCreate   bool          `yaml:"autoCreate" env:"ANALYTICS_AUTO_CREATE"`
	MaxAttempts  int           `yaml:"maxAttempts" env:"ANALYTICS_MAX_ATTEMPTS"`
	WriteTimeout time.Duration `yaml:"writeTimeout" env:"ANALYTICS_WRITE_TIMEOUT"`
	ReadTimeout  time.Duration `yaml:"readTimeout" env:"ANALYTICS_READ_TIMEOUT"`
	BatchTimeout time.Duration `yaml:"batchTimeout" env:"ANALYTICS_BATCH_TIMEOUT"`
	CloseTimeout time.Duration `yaml:"closeTimeout" env:"ANALYTICS_CLOSE_TIMEOUT"`
}

func (c Analytics) Validate() error {
	if strings.TrimSpace(c.Topic) == "" || c.QueueSize <= 0 || c.MaxAttempts <= 0 ||
		c.WriteTimeout <= 0 || c.ReadTimeout <= 0 || c.BatchTimeout <= 0 || c.CloseTimeout <= 0 ||
		c.RequiredAcks < -1 || c.RequiredAcks > 1 {
		return errors.New("invalid kafka.analytics topic, queue size, acknowledgements, attempts or timeouts")
	}
	return nil
}

type Reader struct {
	MaxWait         time.Duration `yaml:"maxWait" env:"KAFKA_MAX_WAIT"`
	LookupTimeout   time.Duration `yaml:"lookupTimeout" env:"KAFKA_LOOKUP_TIMEOUT"`
	RetryDelay      time.Duration `yaml:"retryDelay" env:"KAFKA_RETRY_DELAY"`
	WatchPartitions bool          `yaml:"watchPartitions" env:"KAFKA_WATCH_PARTITIONS"`
}

func (c Reader) Validate() error {
	if c.MaxWait <= 0 || c.LookupTimeout <= 0 || c.RetryDelay <= 0 {
		return errors.New("Kafka reader durations must be positive")
	}
	return nil
}

type Consumer struct {
	WorkersCount    int `yaml:"workersCount" env:"KAFKA_WORKERS_COUNT"`
	WorkerQueueSize int `yaml:"workerQueueSize" env:"KAFKA_WORKER_QUEUE_SIZE"`
	MaxInFlight     int `yaml:"maxInFlight" env:"KAFKA_MAX_IN_FLIGHT"`
	MaxRetries      int `yaml:"maxRetries" env:"KAFKA_MAX_RETRIES"`
	MaxDLQRetries   int `yaml:"maxDlqRetries" env:"KAFKA_MAX_DLQ_RETRIES"`
	Reader          `yaml:",inline"`
	InitialBackoff  time.Duration `yaml:"initialBackoff" env:"KAFKA_INITIAL_BACKOFF"`
	MaxBackoff      time.Duration `yaml:"maxBackoff" env:"KAFKA_MAX_BACKOFF"`
	DLQRequiredAcks int           `yaml:"dlqRequiredAcks" env:"KAFKA_DLQ_REQUIRED_ACKS"`
	AutoCreateDLQ   bool          `yaml:"autoCreateDLQ" env:"KAFKA_AUTO_CREATE_DLQ"`
}

func (c Consumer) Validate() error {
	if c.WorkersCount <= 0 || c.WorkerQueueSize <= 0 || c.MaxInFlight <= 0 {
		return errors.New("kafka.consumer workersCount, workerQueueSize and maxInFlight must be positive")
	}
	if c.MaxRetries <= 0 || c.MaxDLQRetries <= 0 {
		return errors.New("kafka.consumer maxRetries and maxDlqRetries must be positive")
	}
	if c.DLQRequiredAcks != 1 && c.DLQRequiredAcks != -1 {
		return errors.New("DLQ requires broker acknowledgements (1 or -1)")
	}
	if c.InitialBackoff <= 0 || c.MaxBackoff < c.InitialBackoff {
		return errors.New("invalid Kafka consumer retry backoff")
	}
	return c.Reader.Validate()
}

// Subscription fields receive the service-specific env-prefix, e.g. PAYMENT_.
type Subscription struct {
	Topic string `yaml:"topic" env:"TOPIC"`
	Group string `yaml:"group" env:"GROUP"`
	DLQ   string `yaml:"dlq" env:"DLQ"`
}

// Prepare defaults to the effective topic name after YAML and environment overrides.
func (s *Subscription) Prepare() error {
	if s.DLQ == "" {
		s.DLQ = s.Topic + ".dlq"
	}
	if strings.TrimSpace(s.Topic) == "" || strings.TrimSpace(s.Group) == "" || strings.TrimSpace(s.DLQ) == "" || s.DLQ == s.Topic {
		return errors.New("Kafka subscription requires a topic, group and distinct DLQ")
	}
	return nil
}
