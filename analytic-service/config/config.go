package config

import (
	_ "embed"
	"log"
	"sync"
	"time"

	"github.com/Egor-Pomidor-pdf/db_project/common/configfile"
	"github.com/Egor-Pomidor-pdf/db_project/common/kafkaconfig"
)

//go:embed config.yaml
var defaults []byte

var (
	instance *Config
	once     sync.Once
)

func Instance() *Config {
	once.Do(func() {
		instance = &Config{}
		if err := configfile.Load(defaults, instance); err != nil {
			log.Fatalf("config error: %s", err)
		}
		if instance.Kafka.Enabled {
			if err := instance.Kafka.Connection.Validate(); err != nil {
				log.Fatal(err)
			}
			if err := instance.Kafka.Reader.Validate(); err != nil {
				log.Fatal(err)
			}
			if instance.Kafka.Topic == "" || instance.Kafka.GroupID == "" || instance.Batcher.Size <= 0 || instance.Batcher.FlushInterval <= 0 {
				log.Fatal("invalid analytics subscription or batch settings")
			}
		}
	})
	return instance
}

type ServerConfig struct {
	HTTPAddr string `yaml:"httpAddr" env:"HTTP_ADDR"`
}

type ClickHouseConfig struct {
	Addrs    []string      `yaml:"addrs" env:"CLICKHOUSE_ADDRS" env-separator:","`
	Database string        `yaml:"database" env:"CLICKHOUSE_DATABASE"`
	Username string        `yaml:"username" env:"CLICKHOUSE_USERNAME"`
	Password string        `yaml:"password" env:"CLICKHOUSE_PASSWORD"`
	Timeout  time.Duration `yaml:"timeout" env:"CLICKHOUSE_TIMEOUT"`
}

type KafkaConfig struct {
	kafkaconfig.Connection `yaml:",inline"`
	kafkaconfig.Reader     `yaml:",inline"`
	Topic                  string `yaml:"topic" env:"KAFKA_TOPIC,ANALYTIC_TOPIC"`
	GroupID                string `yaml:"groupId" env:"KAFKA_GROUP_ID"`
	Enabled                bool   `yaml:"enabled" env:"KAFKA_ENABLED"`
}

type BatcherConfig struct {
	Size          int           `yaml:"size" env:"BATCHER_SIZE"`
	FlushInterval time.Duration `yaml:"flushInterval" env:"BATCHER_FLUSH_INTERVAL"`
}

type LoggerConfig struct {
	Level string `yaml:"level" env:"LOG_LEVEL"`
}

type GracefulConfig struct {
	Timeout time.Duration `yaml:"timeout" env:"GRACEFUL_TIMEOUT"`
}

type Config struct {
	Env        string           `yaml:"env" env:"APP_ENV"`
	Server     ServerConfig     `yaml:"server"`
	ClickHouse ClickHouseConfig `yaml:"clickhouse"`
	Kafka      KafkaConfig      `yaml:"kafka"`
	Batcher    BatcherConfig    `yaml:"batcher"`
	Logger     LoggerConfig     `yaml:"logger"`
	Graceful   GracefulConfig   `yaml:"graceful"`
}
