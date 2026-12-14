package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/meindokuse/cloud-drive/order-service/config"
	"github.com/meindokuse/cloud-drive/order-service/internal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	if err := internal.Run(ctx, config.Load()); err != nil {
		slog.Error("order service stopped", "error", err)
		os.Exit(1)
	}
}
