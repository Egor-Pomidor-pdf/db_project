package register

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/meindokuse/cloud-drive/identity-service/internal/domain/entity"
	"github.com/meindokuse/cloud-drive/identity-service/internal/pkg/pass"
	"github.com/meindokuse/cloud-drive/identity-service/internal/pkg/terror"
)

type UserCreator interface {
	Create(ctx context.Context, user entity.User) error
}

type Service struct {
	users  UserCreator
	hasher *pass.Hasher
}

func NewService(users UserCreator, hasher *pass.Hasher) *Service {
	return &Service{users: users, hasher: hasher}
}

type RegisterDTO struct {
	Email     string
	Password  string
	FirstName string
	LastName  string
	Phone     *string
}

func (s *Service) Register(ctx context.Context, dto RegisterDTO) error {
	email := entity.NormalizeEmail(dto.Email)
	if !entity.IsValidEmail(email) {
		return terror.NewBadRequestErr("invalid email", nil)
	}
	phone, valid := entity.NormalizePhone(dto.Phone)
	if !valid {
		return terror.NewBadRequestErr("phone must be in E.164 format", nil)
	}
	first, last := strings.TrimSpace(dto.FirstName), strings.TrimSpace(dto.LastName)
	if first == "" || last == "" {
		return terror.NewBadRequestErr("first name and last name are required", nil)
	}
	if len(dto.Password) < 8 || len(dto.Password) > 72 {
		return terror.NewBadRequestErr("password must be 8–72 bytes", nil)
	}
	hash, err := s.hasher.Hash(dto.Password)
	if err != nil {
		return err
	}
	return s.users.Create(ctx, entity.User{
		ID: uuid.New(), Email: email, Phone: phone, PasswordHash: hash,
		FirstName: first, LastName: last, CreatedAt: time.Now().UTC(),
	})
}
