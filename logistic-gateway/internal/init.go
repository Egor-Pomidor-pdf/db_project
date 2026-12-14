package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/meindokuse/cloud-drive/common/bus"
	"github.com/meindokuse/cloud-drive/common/events/logistic"
	"github.com/meindokuse/cloud-drive/common/identity"
	"github.com/meindokuse/cloud-drive/common/outbox"
	"github.com/meindokuse/cloud-drive/logistic-gateway/internal/app"
	"github.com/meindokuse/cloud-drive/logistic-gateway/internal/application"
	"github.com/meindokuse/cloud-drive/logistic-gateway/internal/infrastructure/gateway"
	"github.com/meindokuse/cloud-drive/logistic-gateway/internal/infrastructure/messagebus"
	"github.com/meindokuse/cloud-drive/logistic-gateway/internal/infrastructure/storage"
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
	a.store = &storage.Store{Pool: a.pool}
	return a.store.Init(ctx)
}

func (a *App) initGateways() {
	a.identity = identity.New(a.cfg.IdentityURL, a.cfg.IdentityTimeout)
	a.orders = gateway.Order{URL: a.cfg.OrderURL, Key: a.cfg.InternalKey, Timeout: a.cfg.OrderTimeout}
}

func (a *App) initProducers() error {
	k := a.cfg.Kafka
	var err error
	a.publisher, err = outbox.NewPublisher(a.pool, k.Brokers, k.Outbox, "shipment", map[string]string{
		logistic.ShipmentCreated: k.LogisticsTopic,
		logistic.StatusChanged:   k.LogisticsTopic,
	})
	return err
}

func (a *App) initServices() {
	a.logistics = application.New(a.store, a.orders, a.cfg.InternalKey)
}

func (a *App) initConsumers() {
	k := a.cfg.Kafka
	a.fulfillment = bus.NewConsumer(k.Brokers, k.Consumer, k.Fulfillment, messagebus.Fulfillment(a.logistics))
}

func (a *App) initHTTPServer() {
	router := gin.New()
	router.Use(gin.Recovery())
	router.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusOK) })
	app.Routes(router, a.logistics, a.identity, a.cfg.Scanners)
	a.httpServer = &http.Server{
		Addr:              a.cfg.Server.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: a.cfg.Server.ReadHeaderTimeout,
	}
}
