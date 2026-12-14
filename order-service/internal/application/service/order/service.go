package order

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"

	"github.com/meindokuse/cloud-drive/order-service/internal/domain"
)

var ErrProductUnavailable = errors.New("product service unavailable")

type Product interface {
	// Quote looks up all requested variants in one call. Missing keys mean unknown variants.
	Quote(ctx context.Context, variantIDs []int64) (map[int64]domain.Quote, error)
}

type Delivery struct {
	Group, Topic string
	Partition    int
	Offset       int64
}

type Repository interface {
	CreateWithOutbox(context.Context, *domain.Order) error
	Get(context.Context, uuid.UUID, uuid.UUID) (*domain.Order, error)
	ApplyPayment(context.Context, Delivery, uuid.UUID, bool) error
}

type Service struct {
	product    Product
	repository Repository
}

func New(product Product, repository Repository) *Service { return &Service{product, repository} }

func (s *Service) Create(ctx context.Context, userID, addressID uuid.UUID, lines []domain.Line) (*domain.Order, error) {
	if userID == uuid.Nil || addressID == uuid.Nil || len(lines) == 0 {
		return nil, domain.ErrInvalid
	}
	ids := make([]int64, 0, len(lines))
	seen := make(map[int64]bool, len(lines))
	for _, line := range lines {
		if line.VariantID <= 0 || line.Quantity <= 0 || line.Quantity > math.MaxInt32 || seen[line.VariantID] {
			return nil, domain.ErrInvalid
		}
		seen[line.VariantID] = true
		ids = append(ids, line.VariantID)
	}
	quoteCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	quotes, err := s.product.Quote(quoteCtx, ids)
	cancel()
	if err != nil {
		return nil, errors.Join(ErrProductUnavailable, err)
	}
	o, err := domain.NewOrder(userID, addressID, lines, quotes)
	if err != nil {
		return nil, err
	}
	if err = s.repository.CreateWithOutbox(ctx, o); err != nil {
		return nil, err
	}
	return o, nil
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (*domain.Order, error) {
	return s.repository.Get(ctx, userID, id)
}

func (s *Service) ApplyPayment(ctx context.Context, delivery Delivery, id uuid.UUID, success bool) error {
	return s.repository.ApplyPayment(ctx, delivery, id, success)
}
