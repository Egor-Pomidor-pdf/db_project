package config

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/common/configfile"
	"github.com/Egor-Pomidor-pdf/db_project/common/kafkaconfig"
)

//go:embed config.yaml
var defaults []byte

type Config struct {
	Server                ServerConfig         `yaml:"server"`
	Kafka                 KafkaConfig          `yaml:"kafka"`
	DatabaseURL           string               `yaml:"databaseURL" env:"DATABASE_URL"`
	IdentityGRPCAddr      string               `yaml:"identityGRPCAddr" env:"IDENTITY_GRPC_ADDR"`
	IdentityTimeout       time.Duration        `yaml:"identityTimeout" env:"IDENTITY_TIMEOUT"`
	InternalKey           string               `yaml:"-" env:"LOGISTICS_INTERNAL_KEY"`
	OrderGRPCAddr         string               `yaml:"orderGRPCAddr" env:"ORDER_GRPC_ADDR"`
	OrderTimeout          time.Duration        `yaml:"orderTimeout" env:"ORDER_TIMEOUT"`
	HandoverRetryInterval time.Duration        `yaml:"handoverRetryInterval" env:"HANDOVER_RETRY_INTERVAL"`
	ScannerKeys           string               `yaml:"-" env:"SCANNER_KEYS"`
	Scanners              map[string]uuid.UUID `yaml:"-"`
}

type ServerConfig struct {
	GRPCAddr          string        `yaml:"grpcAddr" env:"GRPC_ADDR"`
	HTTPAddr          string        `yaml:"httpAddr" env:"HTTP_ADDR"`
	ReadHeaderTimeout time.Duration `yaml:"readHeaderTimeout" env:"READ_HEADER_TIMEOUT"`
	ShutdownTimeout   time.Duration `yaml:"shutdownTimeout" env:"SHUTDOWN_TIMEOUT"`
}

type KafkaConfig struct {
	kafkaconfig.Connection `yaml:",inline"`
	Outbox                 kafkaconfig.Outbox       `yaml:"outbox"`
	Consumer               kafkaconfig.Consumer     `yaml:"consumer"`
	LogisticsTopic         string                   `yaml:"logisticsTopic" env:"LOGISTICS_TOPIC"`
	Fulfillment            kafkaconfig.Subscription `yaml:"fulfillment" env-prefix:"FULFILLMENT_"`
}

func Load() (*Config, error) {
	var c Config
	if err := configfile.Load(defaults, &c); err != nil {
		return nil, err
	}
	if c.InternalKey == "" {
		return nil, errors.New("LOGISTICS_INTERNAL_KEY required")
	}
	if c.Server.GRPCAddr == "" || c.Server.HTTPAddr == "" || c.Server.ReadHeaderTimeout <= 0 || c.Server.ShutdownTimeout <= 0 {
		return nil, errors.New("invalid server address or timeout")
	}
	if c.DatabaseURL == "" {
		return nil, errors.New("databaseURL required")
	}
	if c.IdentityGRPCAddr == "" || c.IdentityTimeout <= 0 {
		return nil, errors.New("invalid identity gRPC address or timeout")
	}
	k := &c.Kafka
	if err := k.Connection.Validate(); err != nil {
		return nil, err
	}
	if err := k.Consumer.Validate(); err != nil {
		return nil, err
	}
	if err := k.Outbox.Validate(); err != nil {
		return nil, err
	}
	if c.OrderGRPCAddr == "" || c.OrderTimeout <= 0 || c.HandoverRetryInterval <= 0 || k.LogisticsTopic == "" {
		return nil, errors.New("invalid order settings or logistics topic")
	}
	if json.Unmarshal([]byte(c.ScannerKeys), &c.Scanners) != nil || len(c.Scanners) == 0 {
		return nil, errors.New("invalid or missing SCANNER_KEYS")
	}
	for key, id := range c.Scanners {
		if key == "" || key == c.InternalKey || id == uuid.Nil {
			return nil, errors.New("invalid scanner key or location")
		}
	}
	if err := k.Fulfillment.Prepare(); err != nil {
		return nil, fmt.Errorf("fulfillment: %w", err)
	}
	return &c, nil
}
