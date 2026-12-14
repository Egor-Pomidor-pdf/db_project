package internal

import (
	"context"
	"net/http"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/meindokuse/cloud-drive/common/bus"
	"github.com/meindokuse/cloud-drive/common/httpserver"
	"github.com/meindokuse/cloud-drive/common/identity"
	"github.com/meindokuse/cloud-drive/common/outbox"
	"github.com/meindokuse/cloud-drive/logistic-gateway/config"
	"github.com/meindokuse/cloud-drive/logistic-gateway/internal/application"
	"github.com/meindokuse/cloud-drive/logistic-gateway/internal/infrastructure/gateway"
	"github.com/meindokuse/cloud-drive/logistic-gateway/internal/infrastructure/storage"
)

type App struct {
	cfg       *config.Config
	pool      *pgxpool.Pool
	store     *storage.Store
	identity  *identity.Client
	orders    gateway.Order
	logistics *application.Service

	fulfillment *bus.Consumer
	publisher   *outbox.Publisher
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

	var workers sync.WaitGroup
	workers.Go(func() { a.publisher.Run(ctx) })
	workers.Go(func() { a.fulfillment.Run(ctx) })
	workers.Go(func() { a.logistics.Retry(ctx, a.cfg.HandoverRetryInterval) })

	err := httpserver.Run(ctx, a.httpServer, a.cfg.Server.ShutdownTimeout)
	stop()
	workers.Wait()
	return err
}
