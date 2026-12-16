package internal

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"

	"github.com/Egor-Pomidor-pdf/db_project/common/analytics"
	"github.com/Egor-Pomidor-pdf/db_project/common/pickup"
	"github.com/Egor-Pomidor-pdf/db_project/common/server"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/config"
	authservice "github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/auth"
	userapp "github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/user"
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

	points       *pickup.Client
	users        *userapp.Service
	storages     *storage.Registry
	authServices *authservice.Registry

	grpcServer *grpc.Server
	httpServer *http.Server
}

// New creates a new App instance
func New(_ context.Context) *App {
	return &App{
		cfg: config.Instance(),
	}
}

// Run starts the application
func (a *App) Run(ctx context.Context) error {
	if err := a.init(ctx); err != nil {
		return err
	}
	a.events.Start()
	slog.InfoContext(ctx, "identity-service starting", "http_addr", a.cfg.Server.HTTPAddr, "grpc_addr", a.cfg.Server.GRPCAddr)
	err := server.Run(ctx, a.httpServer, a.grpcServer, a.cfg.Server.GRPCAddr, a.cfg.Graceful.Timeout)
	a.points.Close()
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
	return err
}
