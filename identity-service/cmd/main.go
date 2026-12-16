package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Egor-Pomidor-pdf/db_project/identity-service/config"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/infrastructure/migrations"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/connector/postgres"
)

func main() {
	ctx := context.Background()
	if len(os.Args) > 1 {
		if len(os.Args) != 2 || os.Args[1] != "migrate" {
			slog.Error("usage: identity-service [migrate]")
			os.Exit(2)
		}
		ctx, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		if err := migrate(ctx); err != nil {
			slog.Error("postgres migration failed", "error", err)
			os.Exit(1)
		}
		return
	}
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGTERM, os.Interrupt)
	defer stop()
	if err := internal.New(ctx).Run(ctx); err != nil {
		slog.Error("identity-service stopped", "error", err)
		os.Exit(1)
	}
}

func migrate(ctx context.Context) error {
	pool, err := postgres.NewPool(ctx, config.Instance().Postgres)
	if err != nil {
		return err
	}
	defer pool.Close()
	return migrations.Apply(ctx, pool)
}
