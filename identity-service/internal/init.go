package internal

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/Egor-Pomidor-pdf/db_project/common/analytics"
	"github.com/Egor-Pomidor-pdf/db_project/common/pickup"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/config"
	authv1 "github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/app/auth/v1"
	appmiddleware "github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/app/middleware"
	userv1 "github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/app/user"
	authservice "github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/auth"
	userapp "github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/user"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/infrastructure/migrations"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/infrastructure/storage"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/connector/postgres"
	redisconn "github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/connector/redis"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/jwt"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/pass"
)

func (a *App) init(ctx context.Context) error {
	if err := a.initPostgres(ctx); err != nil {
		return err
	}
	if err := a.initRedis(ctx); err != nil {
		return err
	}
	if err := a.initJWT(ctx); err != nil {
		return err
	}
	a.initHasher()
	a.initStorages()
	a.initKafkaProducer()
	a.initServices()
	if err := a.initHTTPServer(ctx); err != nil {
		return err
	}
	return nil
}

func (a *App) initPostgres(ctx context.Context) error {
	pool, err := postgres.NewPool(ctx, a.cfg.Postgres)
	if err != nil {
		return err
	}
	if err := migrations.Apply(ctx, pool); err != nil {
		pool.Close()
		return err
	}
	a.pool = pool
	slog.InfoContext(ctx, "postgres connected", "host", a.cfg.Postgres.Host)
	return nil
}

func (a *App) initRedis(ctx context.Context) error {
	rdb, err := redisconn.NewClient(ctx, a.cfg.Redis)
	if err != nil {
		return err
	}
	a.rdb = rdb
	slog.InfoContext(ctx, "redis connected", "addr", a.cfg.Redis.Addr)
	return nil
}

func (a *App) initJWT(ctx context.Context) error {
	jwtManager, err := jwt.NewManager(
		a.cfg.JWT.SecretKey,
		a.cfg.JWT.RefreshSecret,
		a.cfg.JWT.Issuer,
		a.cfg.JWT.AccessTTL,
		a.cfg.JWT.RefreshTTL,
		a.cfg.JWT.GracePeriod,
	)
	if err != nil {
		return err
	}
	a.jwt = jwtManager
	slog.InfoContext(ctx, "jwt manager initialized", "issuer", a.cfg.JWT.Issuer)
	return nil
}

func (a *App) initHasher() {
	a.hasher = pass.New(a.cfg.Pass.Cost)
}

func (a *App) initStorages() {
	a.storages = storage.NewRegistry(a.pool, a.rdb)
}

func (a *App) initKafkaProducer() {
	a.events = analytics.New(a.cfg.Kafka.Brokers, a.cfg.Kafka.Analytics)
}

func (a *App) initServices() {
	a.authServices = authservice.NewRegistry(a.storages.User, a.storages.Session, a.jwt, a.hasher, a.events)
}

func (a *App) initHTTPServer(_ context.Context) error {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(appmiddleware.Logging())

	corsConfig := config.DefaultCORSConfig()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     corsConfig.AllowOrigins,
		AllowMethods:     corsConfig.AllowMethods,
		AllowHeaders:     corsConfig.AllowHeaders,
		AllowCredentials: corsConfig.AllowCredentials,
		ExposeHeaders:    corsConfig.ExposeHeaders,
		MaxAge:           corsConfig.MaxAge,
	}))

	router.GET("/healthz", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	authHandler := authv1.NewAuthService(a.authServices, a.cfg.Controller)

	// --- Public auth routes (no JWT required) ---
	authPublic := router.Group("/auth")
	authPublic.POST("/register", authHandler.Register)
	authPublic.POST("/login", authHandler.Login)
	authPublic.POST("/refresh", authHandler.Refresh)
	authPublic.POST("/introspect", authHandler.Introspect)
	authPublic.GET("/validate", authHandler.Validate)

	// --- Private auth routes ---
	authPrivate := router.Group("/auth")
	authPrivate.Use(authHandler.RequireUser())
	authPrivate.POST("/logout", authHandler.Logout)
	authPrivate.POST("/logout-all", authHandler.LogoutAll)
	authPrivate.GET("/sessions", authHandler.Sessions)
	authPrivate.DELETE("/sessions/:session_id", authHandler.RevokeSession)

	userv1.New(userapp.New(a.storages.User, pickup.Client{URL: a.cfg.LogisticsURL, Timeout: a.cfg.LogisticsTimeout})).Routes(router.Group("/users", authHandler.RequireUser()))
	a.httpServer = &http.Server{
		Addr:              a.cfg.Server.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	return nil
}
