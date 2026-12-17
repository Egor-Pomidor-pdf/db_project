package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/Egor-Pomidor-pdf/db_project/common/bus"
	"github.com/Egor-Pomidor-pdf/db_project/common/kafkaconfig"
	"github.com/Egor-Pomidor-pdf/db_project/payment-mock/internal/infrastructure/messagebus"
)

func env(name, fallback string) string {
	if v, ok := os.LookupEnv(name); ok {
		return strings.TrimSpace(v)
	}
	return fallback
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("payment-mock stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	percent, err := strconv.Atoi(env("PAYMENT_SUCCESS_PERCENT", "90"))
	if err != nil || percent < 0 || percent > 100 {
		return errors.New("PAYMENT_SUCCESS_PERCENT must be 0..100")
	}
	brokers := strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ",")
	for i, b := range brokers {
		brokers[i] = strings.TrimSpace(b)
		if brokers[i] == "" {
			return errors.New("empty Kafka broker")
		}
	}
	sub := kafkaconfig.Subscription{Topic: env("ORDER_TOPIC", "orders.events"), Group: env("PAYMENT_MOCK_GROUP", "payment-mock-v1")}
	if err = sub.Prepare(); err != nil {
		return err
	}
	topic := env("PAYMENT_TOPIC", "payments.events")
	if topic == "" || topic == sub.Topic || topic == sub.DLQ {
		return errors.New("invalid PAYMENT_TOPIC")
	}
	cfg := kafkaconfig.Consumer{
		WorkersCount: 4, WorkerQueueSize: 32, MaxInFlight: 128, MaxRetries: 3, MaxDLQRetries: 3,
		Reader:         kafkaconfig.Reader{MaxWait: time.Second, LookupTimeout: 3 * time.Second, RetryDelay: time.Second, WatchPartitions: true},
		InitialBackoff: 100 * time.Millisecond, MaxBackoff: 3 * time.Second, DLQRequiredAcks: -1, AutoCreateDLQ: true,
	}
	if err = cfg.Validate(); err != nil {
		return err
	}
	writer := &kafka.Writer{Addr: kafka.TCP(brokers...), Topic: topic, Balancer: &kafka.Hash{}, RequiredAcks: kafka.RequireAll,
		AllowAutoTopicCreation: true, BatchSize: 1, MaxAttempts: 3, WriteTimeout: 5 * time.Second}
	defer writer.Close()
	slog.Info("starting payment-mock", "from", sub.Topic, "to", topic, "success_percent", percent)
	bus.NewConsumer(brokers, cfg, sub, messagebus.Orders(writer, percent)).Run(ctx)
	if ctx.Err() == nil {
		return errors.New("Kafka consumer stopped unexpectedly")
	}
	return nil
}
