package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/config"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration failed", "error", err)
		os.Exit(1)
	}
	if err := internal.New(cfg).Run(ctx); err != nil {
		slog.Error("logistic-gateway stopped", "error", err)
		os.Exit(1)
	}
}
