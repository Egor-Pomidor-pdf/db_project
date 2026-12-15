package pickup

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain/entity"
)

type Storage struct {
	pool *pgxpool.Pool
}

func NewStorage(pool *pgxpool.Pool) *Storage { return &Storage{pool: pool} }

func (s *Storage) ListActive(ctx context.Context, city string) ([]entity.PickupPoint, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,city,address,work_hours,is_active FROM pickup_points WHERE is_active AND ($1='' OR city=$1) ORDER BY id`, city)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[entity.PickupPoint])
}

func (s *Storage) FindByID(ctx context.Context, id uuid.UUID) (entity.PickupPoint, error) {
	var p entity.PickupPoint
	err := s.pool.QueryRow(ctx, "SELECT id,city,address,work_hours,is_active FROM pickup_points WHERE id=$1", id).Scan(&p.ID, &p.City, &p.Address, &p.Hours, &p.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.PickupPoint{}, domain.NotFound
	}
	return p, err
}
