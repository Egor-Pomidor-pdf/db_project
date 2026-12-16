package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"

	"github.com/Egor-Pomidor-pdf/db_project/common/analytics"
	orderv1 "github.com/Egor-Pomidor-pdf/db_project/common/api/order/v1"
	"github.com/Egor-Pomidor-pdf/db_project/common/bus"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/order"
	"github.com/Egor-Pomidor-pdf/db_project/common/identity"
	"github.com/Egor-Pomidor-pdf/db_project/common/outbox"
	"github.com/Egor-Pomidor-pdf/db_project/common/pickup"
	grpcapi "github.com/Egor-Pomidor-pdf/db_project/order-service/internal/app/grpc"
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
	if err := a.initGateways(); err != nil {
		a.pool.Close()
		return fmt.Errorf("gRPC clients: %w", err)
	}
	if err := a.initProducers(); err != nil {
		a.closeGateways()
		a.pool.Close()
		return fmt.Errorf("kafka: %w", err)
	}
	a.initServices()
	a.initConsumers()
	a.initGRPCServer()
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

func (a *App) initGateways() error {
	var err error
	a.identity, err = identity.New(a.cfg.IdentityGRPCAddr, a.cfg.IdentityTimeout)
	if err != nil {
		return err
	}
	a.points, err = pickup.New(a.cfg.LogisticsGRPCAddr, a.cfg.LogisticsTimeout)
	if err != nil {
		a.identity.Close()
		return err
	}
	a.products = product.NewLocal()
	return nil
}

func (a *App) closeGateways() {
	a.identity.Close()
	a.points.Close()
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
	v1.New(a.orders, a.identity, a.points).Routes(router)
	a.httpServer = &http.Server{
		Addr:              a.cfg.Server.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: a.cfg.Server.ReadHeaderTimeout,
	}
}

func (a *App) initGRPCServer() {
	a.grpcServer = grpc.NewServer()
	orderv1.RegisterOrderServer(a.grpcServer, grpcapi.New(a.orders, a.cfg.InternalKey))
}
