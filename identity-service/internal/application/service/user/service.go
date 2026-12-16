package user

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/domain/entity"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/terror"
)

type Repository interface {
	FindByID(context.Context, uuid.UUID) (*entity.User, error)
	UpdateProfile(context.Context, uuid.UUID, entity.ProfilePatch) (*entity.User, error)
	HasPoint(context.Context, uuid.UUID, uuid.UUID) (bool, error)
	ListAddresses(context.Context, uuid.UUID) ([]entity.UserAddress, error)
	CreateAddress(context.Context, entity.UserAddress) (*entity.UserAddress, error)
	DeleteAddress(context.Context, uuid.UUID, uuid.UUID) error
}

type Points interface {
	Check(context.Context, uuid.UUID) error
}

type Service struct {
	repo   Repository
	points Points
}

func New(repo Repository, points Points) *Service { return &Service{repo, points} }

func (s *Service) Profile(ctx context.Context, userID uuid.UUID) (*entity.User, error) {
	return s.repo.FindByID(ctx, userID)
}

func (s *Service) UpdateProfile(ctx context.Context, userID uuid.UUID, patch entity.ProfilePatch) (*entity.User, error) {
	patch.FirstName = trimmed(patch.FirstName)
	patch.LastName = trimmed(patch.LastName)
	if (patch.FirstName == nil && patch.LastName == nil) || blank(patch.FirstName) || blank(patch.LastName) {
		return nil, terror.NewBadRequestErr("provide a non-empty first or last name", nil)
	}
	return s.repo.UpdateProfile(ctx, userID, patch)
}

func (s *Service) ListAddresses(ctx context.Context, userID uuid.UUID) ([]entity.UserAddress, error) {
	return s.repo.ListAddresses(ctx, userID)
}

func (s *Service) AddAddress(ctx context.Context, userID, pointID uuid.UUID) (*entity.UserAddress, error) {
	if pointID == uuid.Nil {
		return nil, terror.NewBadRequestErr("pickup_point_id required", nil)
	}
	if err := s.points.Check(ctx, pointID); err != nil {
		return nil, err
	}
	return s.repo.CreateAddress(ctx, entity.UserAddress{ID: uuid.New(), UserID: userID, PickupPointID: pointID})
}

func (s *Service) DeleteAddress(ctx context.Context, userID, id uuid.UUID) error {
	return s.repo.DeleteAddress(ctx, userID, id)
}

func trimmed(value *string) *string {
	if value == nil {
		return nil
	}
	result := strings.TrimSpace(*value)
	return &result
}

func blank(value *string) bool { return value != nil && *value == "" }

func (s *Service) HasPoint(ctx context.Context, userID, pointID uuid.UUID) (bool, error) {
	return s.repo.HasPoint(ctx, userID, pointID)
}
