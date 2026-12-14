package internal

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/meindokuse/cloud-drive/common/events/analytic"
	"github.com/meindokuse/cloud-drive/common/events/order"
	"github.com/meindokuse/cloud-drive/common/outbox"
	"github.com/meindokuse/cloud-drive/order-service/config"
	v1 "github.com/meindokuse/cloud-drive/order-service/internal/app/order/v1"
	app "github.com/meindokuse/cloud-drive/order-service/internal/application/service/order"
	"github.com/meindokuse/cloud-drive/order-service/internal/infrastructure/gateway/identity"
	"github.com/meindokuse/cloud-drive/order-service/internal/infrastructure/gateway/product"
	"github.com/meindokuse/cloud-drive/order-service/internal/infrastructure/messagebus"
	"github.com/meindokuse/cloud-drive/order-service/internal/infrastructure/storage"
)

func Run(parent context.Context, cfg config.Config) error {
	ctx, stop := context.WithCancel(parent)
	defer stop()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	store := storage.New(pool)
	if err = store.Migrate(ctx); err != nil {
		return err
	}

	orders := app.New(product.NewLocal(), store)
	router := gin.New()
	router.Use(gin.Recovery())
	router.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusOK) })
	v1.Routes(router, orders, identity.New(cfg.IdentityURL))
	server := &http.Server{Addr: cfg.Addr, Handler: router, ReadHeaderTimeout: 5 * time.Second}
	consumer := messagebus.NewConsumer(cfg.Brokers, cfg.PaymentTopic, cfg.Group, cfg.DLQ, orders)
	var workers sync.WaitGroup
	workers.Go(func() {
		outbox.RunPublisher(ctx, pool, cfg.Brokers, "order", map[string]string{
			order.OrderCreated{}.EventType(): cfg.OrderTopic,
			analytic.OrderPaid:               cfg.AnalyticTopic,
		})
	})
	workers.Go(func() { consumer.Run(ctx) })
	serverErr := make(chan error, 1)
	go func() { serverErr <- server.ListenAndServe() }()
	select {
	case <-ctx.Done():
	case err = <-serverErr:
	}
	stop()
	drain, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if shutdownErr := server.Shutdown(drain); shutdownErr != nil {
		server.Close()
		if err == nil {
			err = shutdownErr
		}
	}
	workers.Wait()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
