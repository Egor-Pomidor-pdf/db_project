package user

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/meindokuse/cloud-drive/identity-service/internal/domain/entity"
	"github.com/meindokuse/cloud-drive/identity-service/internal/pkg/terror"
)

type Repository interface {
	FindByID(context.Context, uuid.UUID) (*entity.User, error)
	UpdateProfile(context.Context, uuid.UUID, entity.ProfilePatch) (*entity.User, error)
	ListAddresses(context.Context, uuid.UUID) ([]entity.UserAddress, error)
	CreateAddress(context.Context, entity.UserAddress) (*entity.UserAddress, error)
	UpdateAddress(context.Context, uuid.UUID, uuid.UUID, entity.AddressPatch) (*entity.UserAddress, error)
	DeleteAddress(context.Context, uuid.UUID, uuid.UUID) error
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service { return &Service{repo: repo} }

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

func (s *Service) AddAddress(ctx context.Context, userID uuid.UUID, city, address string, primary bool) (*entity.UserAddress, error) {
	city, address = strings.TrimSpace(city), strings.TrimSpace(address)
	if city == "" || address == "" {
		return nil, terror.NewBadRequestErr("city and address are required", nil)
	}
	return s.repo.CreateAddress(ctx, entity.UserAddress{
		ID: uuid.New(), UserID: userID, City: city, Address: address, IsDefault: primary,
	})
}

func (s *Service) UpdateAddress(ctx context.Context, userID, id uuid.UUID, patch entity.AddressPatch) (*entity.UserAddress, error) {
	patch.City = trimmed(patch.City)
	patch.Address = trimmed(patch.Address)
	if (patch.City == nil && patch.Address == nil && !patch.MakeDefault) || blank(patch.City) || blank(patch.Address) {
		return nil, terror.NewBadRequestErr("provide city, address, or is_default: true", nil)
	}
	return s.repo.UpdateAddress(ctx, userID, id, patch)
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
