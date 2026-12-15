package pickup

import (
	"context"

	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain/entity"
)

type Repository interface {
	ListActive(context.Context, string) ([]entity.PickupPoint, error)
	FindByID(context.Context, uuid.UUID) (entity.PickupPoint, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) List(ctx context.Context, city string) ([]entity.PickupPoint, error) {
	return s.repo.ListActive(ctx, city)
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (entity.PickupPoint, error) {
	return s.repo.FindByID(ctx, id)
}
