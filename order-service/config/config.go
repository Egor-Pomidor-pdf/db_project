package config

import (
	"os"
	"strings"
)

type Config struct {
	Addr, DatabaseURL, IdentityURL                      string
	Brokers                                             []string
	AnalyticTopic, OrderTopic, PaymentTopic, Group, DLQ string
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func Load() Config {
	topic := env("PAYMENT_TOPIC", "payments.events")
	return Config{
		Addr:          env("HTTP_ADDR", ":8083"),
		DatabaseURL:   env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/orders?sslmode=disable"),
		IdentityURL:   env("IDENTITY_URL", "http://localhost"),
		Brokers:       strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ","),
		AnalyticTopic: env("ANALYTIC_TOPIC", "analytic.event"),
		OrderTopic:    env("ORDER_TOPIC", "orders.events"),
		PaymentTopic:  topic,
		Group:         env("PAYMENT_GROUP", "order-service-payments-v1"),
		DLQ:           env("PAYMENT_DLQ", topic+".dlq"),
	}
}
