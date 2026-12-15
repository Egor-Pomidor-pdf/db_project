package storage

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/infrastructure/storage/pickup"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/infrastructure/storage/shipment"
)

type Registry struct {
	Pickup   *pickup.Storage
	Shipment *shipment.Storage
}

func NewRegistry(pool *pgxpool.Pool) *Registry {
	return &Registry{
		Pickup:   pickup.NewStorage(pool),
		Shipment: shipment.NewStorage(pool),
	}
}
