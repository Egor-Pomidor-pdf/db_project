package register

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/common/events/analytic"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/domain/entity"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/pass"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/terror"
)

type UserCreator interface {
	Create(ctx context.Context, user entity.User) error
}

type Publisher interface{ Publish(analytic.AnalyticEvent) }
type Service struct {
	events Publisher
	users  UserCreator
	hasher *pass.Hasher
}

func NewService(users UserCreator, hasher *pass.Hasher, events Publisher) *Service {
	return &Service{users: users, hasher: hasher, events: events}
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
	user := entity.User{
		ID: uuid.New(), Email: email, Phone: phone, PasswordHash: hash,
		FirstName: first, LastName: last, CreatedAt: time.Now().UTC(),
	}
	if err := s.users.Create(ctx, user); err != nil {
		return err
	}
	s.events.Publish(analytic.NewUserRegistered(user.ID, user.CreatedAt))
	return nil
}
