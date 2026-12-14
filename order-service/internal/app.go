package internal

import (
	"context"
	"net/http"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/meindokuse/cloud-drive/common/analytics"
	"github.com/meindokuse/cloud-drive/common/bus"
	"github.com/meindokuse/cloud-drive/common/httpserver"
	"github.com/meindokuse/cloud-drive/common/identity"
	"github.com/meindokuse/cloud-drive/common/outbox"
	"github.com/meindokuse/cloud-drive/common/pickup"
	"github.com/meindokuse/cloud-drive/order-service/config"
	orderservice "github.com/meindokuse/cloud-drive/order-service/internal/application/service/order"
	"github.com/meindokuse/cloud-drive/order-service/internal/infrastructure/storage"
)

type App struct {
	cfg      *config.Config
	pool     *pgxpool.Pool
	store    *storage.Store
	identity *identity.Client
	products orderservice.Product
	points   pickup.Client
	orders   *orderservice.Service

	events     *analytics.Producer
	payments   *bus.Consumer
	shipments  *bus.Consumer
	publisher  *outbox.Publisher
	httpServer *http.Server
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
	a.events.Start()
	defer a.events.Close()

	var workers sync.WaitGroup
	workers.Go(func() { a.publisher.Run(ctx) })
	workers.Go(func() { a.payments.Run(ctx) })
	workers.Go(func() { a.shipments.Run(ctx) })

	err := httpserver.Run(ctx, a.httpServer, a.cfg.Server.ShutdownTimeout)
	stop()
	workers.Wait()
	return err
}
