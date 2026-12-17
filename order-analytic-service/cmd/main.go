package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Egor-Pomidor-pdf/db_project/order-analytic-service/internal/app"
	"github.com/Egor-Pomidor-pdf/db_project/order-analytic-service/internal/application"
	"github.com/Egor-Pomidor-pdf/db_project/order-analytic-service/internal/infrastructure/storage"
)

func main() {
	if err := run(); err != nil {
		slog.Error("order analytics stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	key := os.Getenv("ORDER_ANALYTICS_KEY")
	if len(key) < 32 || key == os.Getenv("PGPASSWORD") {
		return errors.New("set independent ORDER_ANALYTICS_KEY of at least 32 characters")
	}
	pool, err := storage.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	reports := application.Service{Reader: storage.Reader{Pool: pool}}
	server := &http.Server{
		Addr:              ":8085",
		Handler:           app.Routes(reports, key, pool.Ping),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
