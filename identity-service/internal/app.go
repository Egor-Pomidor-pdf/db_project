package internal

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/Egor-Pomidor-pdf/db_project/common/analytics"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/config"
	authservice "github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/auth"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/infrastructure/storage"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/closer"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/jwt"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/pass"
)

// App is the main application structure
type App struct {
	cfg *config.Config

	events *analytics.Producer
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

	a.events.Start()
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

	a.events.Close()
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
