package internal

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"

	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/config"
	analytic "github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/application/service/analytic"
	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/infrastructure/messagebus"
	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/infrastructure/storage"
	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/pkg/logger"
)

type App struct {
	cfg        *config.Config
	chConn     driver.Conn
	storages   *storage.Registry
	services   *analytic.Registry
	httpSrv    *http.Server
	messageBus *messagebus.Registry
}

func New(_ context.Context) *App {
	return &App{cfg: config.Instance()}
}

func (a *App) Run(ctx context.Context) {
	logger.Init(a.cfg.Logger.Level)

	if err := a.init(ctx); err != nil {
		slog.ErrorContext(ctx, "init failed", "error", err)
		os.Exit(1)
	}

	consumerCtx, stopConsumer := context.WithCancel(ctx)
	done := make(chan struct{})

	if a.messageBus.Consumer != nil {
		go func() { defer close(done); a.messageBus.Consumer.Start(consumerCtx) }()
	} else {
		close(done)
	}

	go func() {
		slog.InfoContext(ctx, "analytic-service starting", "http_addr", a.cfg.Server.HTTPAddr)
		if err := a.httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.ErrorContext(ctx, "http server error", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(ctx, a.cfg.Graceful.Timeout)
	defer cancel()
	_ = a.httpSrv.Shutdown(shutdownCtx)

	stopConsumer()
	select {
	case <-done:
		if err := a.chConn.Close(); err != nil {
			slog.Error("ClickHouse close failed", "error", err)
		}
	case <-shutdownCtx.Done():
		slog.Warn("analytics shutdown timed out")
	}
}
