package config

import (
	_ "embed"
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
	Server            ServerConfig  `yaml:"server"`
	Kafka             KafkaConfig   `yaml:"kafka"`
	DatabaseURL       string        `yaml:"databaseURL" env:"DATABASE_URL"`
	IdentityGRPCAddr  string        `yaml:"identityGRPCAddr" env:"IDENTITY_GRPC_ADDR"`
	IdentityTimeout   time.Duration `yaml:"identityTimeout" env:"IDENTITY_TIMEOUT"`
	InternalKey       string        `yaml:"-" env:"LOGISTICS_INTERNAL_KEY"`
	LogisticsGRPCAddr string        `yaml:"logisticsGRPCAddr" env:"LOGISTICS_GRPC_ADDR"`
	LogisticsTimeout  time.Duration `yaml:"logisticsTimeout" env:"LOGISTICS_TIMEOUT"`
	ProductTimeout    time.Duration `yaml:"productTimeout" env:"PRODUCT_TIMEOUT"`
	WarehouseID       uuid.UUID     `yaml:"warehouseID" env:"WAREHOUSE_ID"`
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
	OrderTopic             string                   `yaml:"orderTopic" env:"ORDER_TOPIC"`
	FulfillmentTopic       string                   `yaml:"fulfillmentTopic" env:"FULFILLMENT_TOPIC"`
	Analytics              kafkaconfig.Analytics    `yaml:"analytics"`
	Payments               PaymentConfig            `yaml:"payments" env-prefix:"PAYMENT_"`
	Logistics              kafkaconfig.Subscription `yaml:"logistics" env-prefix:"LOGISTICS_"`
}

type PaymentConfig struct {
	kafkaconfig.Subscription `yaml:",inline"`
	LookupAttempts           int `yaml:"lookupAttempts" env:"LOOKUP_ATTEMPTS"`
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
	if c.ProductTimeout <= 0 {
		return nil, errors.New("productTimeout must be positive")
	}
	if c.LogisticsGRPCAddr == "" || c.LogisticsTimeout <= 0 || c.WarehouseID == uuid.Nil {
		return nil, errors.New("invalid logistics settings or WAREHOUSE_ID")
	}
	if k.OrderTopic == "" || k.FulfillmentTopic == "" || k.Payments.LookupAttempts <= 0 {
		return nil, errors.New("invalid order topics or payment lookup attempts")
	}
	if err := k.Analytics.Validate(); err != nil {
		return nil, err
	}
	if err := k.Payments.Prepare(); err != nil {
		return nil, fmt.Errorf("payments: %w", err)
	}
	if err := k.Logistics.Prepare(); err != nil {
		return nil, fmt.Errorf("logistics: %w", err)
	}
	return &c, nil
}
