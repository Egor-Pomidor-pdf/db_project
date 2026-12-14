package internal

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/meindokuse/cloud-drive/common/events/analytic"
	"github.com/meindokuse/cloud-drive/common/outbox"
	"github.com/meindokuse/cloud-drive/identity-service/config"
	authservice "github.com/meindokuse/cloud-drive/identity-service/internal/application/service/auth"
	"github.com/meindokuse/cloud-drive/identity-service/internal/infrastructure/storage"
	"github.com/meindokuse/cloud-drive/identity-service/internal/pkg/closer"
	"github.com/meindokuse/cloud-drive/identity-service/internal/pkg/jwt"
	"github.com/meindokuse/cloud-drive/identity-service/internal/pkg/pass"
)

// App is the main application structure
type App struct {
	cfg *config.Config

	pool   *pgxpool.Pool
	rdb    *redis.Client
	jwt    *jwt.Manager
	hasher *pass.Hasher

	storages     *storage.Registry
	authServices *authservice.Registry

	httpServer *http.Server
}

// New creates a new App instance
func New(_ context.Context) *App {
	return &App{
		cfg: config.Instance(),
	}
}

// Run starts the application
func (a *App) Run(ctx context.Context) {
	if err := a.init(ctx); err != nil {
		slog.ErrorContext(ctx, "initialization failed", "error", err)
		os.Exit(1)
	}

	publisherCtx, stopPublisher := context.WithCancel(ctx)
	var publisher sync.WaitGroup
	publisher.Go(func() {
		outbox.RunPublisher(publisherCtx, a.pool, a.cfg.Kafka.Brokers, "user", map[string]string{
			analytic.UserRegistered: a.cfg.Kafka.AnalyticTopic,
		})
	})

	go func() {
		slog.InfoContext(ctx, "identity-service starting", "http_addr", a.cfg.Server.HTTPAddr)
		if err := a.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.ErrorContext(ctx, "http server error", "error", err)
			os.Exit(1)
		}
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)
	<-shutdown

	slog.InfoContext(ctx, "shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(ctx, a.cfg.Graceful.Timeout)
	defer cancel()

	// Stop accepting HTTP traffic first.
	if err := a.httpServer.Shutdown(shutdownCtx); err != nil {
		slog.ErrorContext(ctx, "http shutdown error", "error", err)
	}

	stopPublisher()
	publisher.Wait()
	c := closer.New(a.cfg.Graceful.Timeout)
	c.Add(func(_ context.Context) error {
		a.pool.Close()
		return nil
	})
	c.Add(func(ctx context.Context) error {
		return a.rdb.Close()
	})
	c.CloseAll()

	slog.InfoContext(ctx, "identity-service stopped")
}
