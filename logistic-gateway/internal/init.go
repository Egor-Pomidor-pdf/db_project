package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"

	pickupv1 "github.com/Egor-Pomidor-pdf/db_project/common/api/pickup/v1"
	"github.com/Egor-Pomidor-pdf/db_project/common/bus"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
	"github.com/Egor-Pomidor-pdf/db_project/common/identity"
	"github.com/Egor-Pomidor-pdf/db_project/common/outbox"
	grpcapi "github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/app/grpc"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/app/middleware"
	pickuphttp "github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/app/pickup"
	shipmenthttp "github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/app/shipment"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/application/service/pickup"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/application/service/shipment"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/infrastructure/gateway"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/infrastructure/messagebus"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/infrastructure/migrations"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/infrastructure/storage"
)

func (a *App) init(ctx context.Context) error {
	if err := a.initPostgres(ctx); err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	if err := migrations.Apply(ctx, a.pool); err != nil {
		a.pool.Close()
		return fmt.Errorf("migrations: %w", err)
	}
	a.initStorages()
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

func (a *App) initStorages() {
	a.storages = storage.NewRegistry(a.pool)
}

func (a *App) initGateways() error {
	var err error
	a.identity, err = identity.New(a.cfg.IdentityGRPCAddr, a.cfg.IdentityTimeout)
	if err != nil {
		return err
	}
	a.orders, err = gateway.NewOrder(a.cfg.OrderGRPCAddr, a.cfg.InternalKey, a.cfg.OrderTimeout)
	if err != nil {
		a.identity.Close()
		return err
	}

	return nil
}

func (a *App) closeGateways() {
	a.identity.Close()
	a.orders.Close()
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
	a.pickups = pickup.New(a.storages.Pickup)
	a.shipments = shipment.New(a.storages.Shipment, a.orders, a.cfg.InternalKey)
}

func (a *App) initConsumers() {
	k := a.cfg.Kafka
	a.fulfillment = bus.NewConsumer(k.Brokers, k.Consumer, k.Fulfillment, messagebus.Fulfillment(a.shipments))
}

func (a *App) initHTTPServer() {
	router := gin.New()
	router.Use(gin.Recovery())
	router.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusOK) })

	logistics := router.Group("/logistics")
	pickuphttp.New(a.pickups).Routes(logistics.Group("/pickup-points"))

	shipments := shipmenthttp.New(a.shipments)
	shipments.CustomerRoutes(logistics.Group("/orders", middleware.RequireUser(a.identity)))
	shipments.OperatorRoutes(logistics.Group("/operator", middleware.RequireScanner(a.cfg.Scanners)))

	a.httpServer = &http.Server{
		Addr:              a.cfg.Server.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: a.cfg.Server.ReadHeaderTimeout,
	}
}

func (a *App) initGRPCServer() {
	a.grpcServer = grpc.NewServer()
	pickupv1.RegisterPickupServer(a.grpcServer, grpcapi.New(a.pickups))
}
