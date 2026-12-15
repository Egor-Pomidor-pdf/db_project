package internal

import (
	"context"
	"net/http"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Egor-Pomidor-pdf/db_project/common/analytics"
	"github.com/Egor-Pomidor-pdf/db_project/common/bus"
	"github.com/Egor-Pomidor-pdf/db_project/common/httpserver"
	"github.com/Egor-Pomidor-pdf/db_project/common/identity"
	"github.com/Egor-Pomidor-pdf/db_project/common/outbox"
	"github.com/Egor-Pomidor-pdf/db_project/common/pickup"
	"github.com/Egor-Pomidor-pdf/db_project/order-service/config"
	orderservice "github.com/Egor-Pomidor-pdf/db_project/order-service/internal/application/service/order"
	"github.com/Egor-Pomidor-pdf/db_project/order-service/internal/infrastructure/storage"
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
