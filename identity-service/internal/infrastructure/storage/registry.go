package storage

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/meindokuse/cloud-drive/identity-service/internal/infrastructure/storage/session"
	"github.com/meindokuse/cloud-drive/identity-service/internal/infrastructure/storage/user"
	"github.com/redis/go-redis/v9"
)

type Registry struct {
	User    *user.Storage
	Session *session.Storage
}

func NewRegistry(pool *pgxpool.Pool, rdb *redis.Client) *Registry {
	return &Registry{User: user.NewStorage(pool), Session: session.NewStorage(rdb)}
}
