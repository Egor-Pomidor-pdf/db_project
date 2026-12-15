package shipment

import (
	"context"

	"github.com/google/uuid"

	l "github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/order"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain/entity"
)

type Repository interface {
	Create(context.Context, order.Fulfillment) error
	Scan(context.Context, uuid.UUID, entity.Scan, func(uuid.UUID, string) []byte) (l.Transition, error)
	Issue(context.Context, uuid.UUID, uuid.UUID, []byte) error
	Pending(context.Context) ([]l.Transition, error)
	Synced(context.Context, uuid.UUID) error
	List(context.Context, uuid.UUID) ([]entity.Shipment, error)
	Get(context.Context, uuid.UUID, uuid.UUID) (entity.Shipment, error)
	Tracking(context.Context, uuid.UUID, uuid.UUID) ([]entity.Track, error)
}

type Orders interface {
	Complete(context.Context, l.Transition) error
}

type Service struct {
	repo   Repository
	orders Orders
	secret []byte
}

func New(repo Repository, orders Orders, secret string) *Service {
	return &Service{repo: repo, orders: orders, secret: []byte(secret)}
}

func (s *Service) Fulfill(ctx context.Context, f order.Fulfillment) error {
	if err := entity.ValidateFulfillment(f); err != nil {
		return err
	}
	return s.repo.Create(ctx, f)
}

func (s *Service) Scan(ctx context.Context, loc uuid.UUID, in entity.Scan) (l.Transition, error) {
	if in.ID == uuid.Nil || in.Barcode == "" || in.Operation == "" {
		return l.Transition{}, domain.Invalid
	}
	e, err := s.repo.Scan(ctx, loc, in, s.digest)
	if err == nil && e.To == l.Delivered {
		s.notify(ctx, e)
	}
	return e, err
}

func (s *Service) List(ctx context.Context, location uuid.UUID) ([]entity.Shipment, error) {
	return s.repo.List(ctx, location)
}

func (s *Service) Get(ctx context.Context, location, id uuid.UUID) (entity.Shipment, error) {
	return s.repo.Get(ctx, location, id)
}

func (s *Service) Tracking(ctx context.Context, user, orderID uuid.UUID) ([]entity.Track, error) {
	return s.repo.Tracking(ctx, user, orderID)
}
