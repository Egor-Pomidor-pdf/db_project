package order

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/common/events/analytic"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
	"github.com/Egor-Pomidor-pdf/db_project/order-service/internal/domain"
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
	ApplyPayment(context.Context, Delivery, uuid.UUID, bool) (*analytic.AnalyticEvent, error)
	ApplyShipment(context.Context, logistic.Transition) error
	Cancel(context.Context, uuid.UUID, uuid.UUID) error
}

type Publisher interface{ Publish(analytic.AnalyticEvent) }
type Service struct {
	productTimeout time.Duration
	warehouse      uuid.UUID
	analytics      Publisher
	product        Product
	repository     Repository
}

func New(product Product, repository Repository, warehouse uuid.UUID, analytics Publisher, productTimeout time.Duration) *Service {
	return &Service{
		product: product, repository: repository, warehouse: warehouse,
		analytics: analytics, productTimeout: productTimeout,
	}
}

func (s *Service) Create(ctx context.Context, userID, pointID uuid.UUID, lines []domain.Line) (*domain.Order, error) {
	if userID == uuid.Nil || pointID == uuid.Nil || len(lines) == 0 {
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
	quoteCtx, cancel := context.WithTimeout(ctx, s.productTimeout)
	quotes, err := s.product.Quote(quoteCtx, ids)
	cancel()
	if err != nil {
		return nil, errors.Join(ErrProductUnavailable, err)
	}
	o, err := domain.NewOrder(userID, pointID, lines, quotes)
	if err != nil {
		return nil, err
	}
	o.WarehouseID = s.warehouse
	if err = s.repository.CreateWithOutbox(ctx, o); err != nil {
		return nil, err
	}
	return o, nil
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (*domain.Order, error) {
	return s.repository.Get(ctx, userID, id)
}

func (s *Service) ApplyPayment(ctx context.Context, delivery Delivery, id uuid.UUID, success bool) error {
	event, err := s.repository.ApplyPayment(ctx, delivery, id, success)
	if err == nil && event != nil {
		s.analytics.Publish(*event)
	}
	return err
}

func (s *Service) Cancel(ctx context.Context, user, id uuid.UUID) error {
	return s.repository.Cancel(ctx, user, id)
}

func (s *Service) ApplyShipment(ctx context.Context, e logistic.Transition) error {
	if !e.Valid() {
		return domain.ErrInvalid
	}
	return s.repository.ApplyShipment(ctx, e)
}
