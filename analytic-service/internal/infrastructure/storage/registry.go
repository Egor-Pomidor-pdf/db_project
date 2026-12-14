package storage

import (
	"context"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"

	eventstorage "github.com/meindokuse/cloud-drive/analytic-service/internal/infrastructure/storage/event"
)

type Registry struct {
	Event *eventstorage.Storage
}

func NewRegistry(ctx context.Context, conn driver.Conn) (*Registry, error) {
	if err := eventstorage.EnsureSchema(ctx, conn); err != nil {
		return nil, fmt.Errorf("ensure schema: %w", err)
	}

	return &Registry{Event: eventstorage.NewStorage(conn)}, nil
}
