package internal

import (
	"context"
	"net/http"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"

	"github.com/Egor-Pomidor-pdf/db_project/common/bus"
	"github.com/Egor-Pomidor-pdf/db_project/common/identity"
	"github.com/Egor-Pomidor-pdf/db_project/common/outbox"
	"github.com/Egor-Pomidor-pdf/db_project/common/server"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/config"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/application/service/pickup"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/application/service/shipment"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/infrastructure/gateway"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/infrastructure/storage"
)

type App struct {
	cfg       *config.Config
	pool      *pgxpool.Pool
	storages  *storage.Registry
	identity  *identity.Client
	orders    *gateway.Order
	pickups   *pickup.Service
	shipments *shipment.Service

	fulfillment *bus.Consumer
	publisher   *outbox.Publisher
	grpcServer  *grpc.Server
	httpServer  *http.Server
}

func New(cfg *config.Config) *App {
	return &App{cfg: cfg}
}

func (a *App) Run(parent context.Context) error {
	ctx, stop := context.WithCancel(parent)
	defer stop()
	if err := a.init(ctx); err != nil {
		return err
	}
	defer a.pool.Close()
	defer a.closeGateways()

	var workers sync.WaitGroup
	workers.Go(func() { a.publisher.Run(ctx) })
	workers.Go(func() { a.fulfillment.Run(ctx) })
	workers.Go(func() { a.shipments.RetryHandovers(ctx, a.cfg.HandoverRetryInterval) })

	err := server.Run(ctx, a.httpServer, a.grpcServer, a.cfg.Server.GRPCAddr, a.cfg.Server.ShutdownTimeout)
	stop()
	workers.Wait()
	return err
}
