package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Egor-Pomidor-pdf/db_project/common/analytics"
	"github.com/Egor-Pomidor-pdf/db_project/common/bus"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/order"
	"github.com/Egor-Pomidor-pdf/db_project/common/identity"
	"github.com/Egor-Pomidor-pdf/db_project/common/outbox"
	"github.com/Egor-Pomidor-pdf/db_project/common/pickup"
	v1 "github.com/Egor-Pomidor-pdf/db_project/order-service/internal/app/order/v1"
	orderservice "github.com/Egor-Pomidor-pdf/db_project/order-service/internal/application/service/order"
	"github.com/Egor-Pomidor-pdf/db_project/order-service/internal/infrastructure/gateway/product"
	"github.com/Egor-Pomidor-pdf/db_project/order-service/internal/infrastructure/messagebus"
	"github.com/Egor-Pomidor-pdf/db_project/order-service/internal/infrastructure/storage"
)

func (a *App) init(ctx context.Context) error {
	if err := a.initPostgres(ctx); err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	if err := a.initStorages(ctx); err != nil {
		a.pool.Close()
		return fmt.Errorf("storage: %w", err)
	}
	a.initGateways()
	if err := a.initProducers(); err != nil {
		a.pool.Close()
		return fmt.Errorf("kafka: %w", err)
	}
	a.initServices()
	a.initConsumers()
	a.initHTTPServer()
	return nil
}

func (a *App) initPostgres(ctx context.Context) error {
	pool, err := pgxpool.New(ctx, a.cfg.DatabaseURL)
	if err != nil {
		return err
	}
	a.pool = pool
	return nil
}

func (a *App) initStorages(ctx context.Context) error {
	a.store = storage.New(a.pool)
	return a.store.Migrate(ctx)
}

func (a *App) initGateways() {
	a.identity = identity.New(a.cfg.IdentityURL, a.cfg.IdentityTimeout)
	a.points = pickup.Client{URL: a.cfg.LogisticsURL, Timeout: a.cfg.LogisticsTimeout}
	a.products = product.NewLocal()
}

func (a *App) initProducers() error {
	k := a.cfg.Kafka
	var err error
	a.events = analytics.New(k.Brokers, k.Analytics)
	a.publisher, err = outbox.NewPublisher(a.pool, k.Brokers, k.Outbox, "order", map[string]string{
		order.OrderCreated{}.EventType(): k.OrderTopic,
		order.FulfillmentRequested:       k.FulfillmentTopic,
	})
	return err
}

func (a *App) initServices() {
	a.orders = orderservice.New(a.products, a.store, a.cfg.WarehouseID, a.events, a.cfg.ProductTimeout)
}

func (a *App) initConsumers() {
	k := a.cfg.Kafka
	a.payments = bus.NewConsumer(k.Brokers, k.Consumer, k.Payments.Subscription,
		messagebus.Payments(a.orders, k.Payments, k.Consumer)).WithKey(messagebus.PaymentKey)
	a.shipments = bus.NewConsumer(k.Brokers, k.Consumer, k.Logistics, messagebus.Shipments(a.orders))
}

func (a *App) initHTTPServer() {
	router := gin.New()
	router.Use(gin.Recovery())
	router.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusOK) })
	v1.New(a.orders, a.identity, a.points, a.cfg.InternalKey).Routes(router)
	a.httpServer = &http.Server{
		Addr:              a.cfg.Server.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: a.cfg.Server.ReadHeaderTimeout,
	}
}
