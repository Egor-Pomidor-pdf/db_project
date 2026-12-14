package application

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"math/big"
	"time"

	"github.com/google/uuid"

	l "github.com/meindokuse/cloud-drive/common/events/logistic"
	"github.com/meindokuse/cloud-drive/common/events/order"
	"github.com/meindokuse/cloud-drive/logistic-gateway/internal/domain"
)

type Repository interface {
	Create(context.Context, order.Fulfillment) error
	Scan(context.Context, uuid.UUID, domain.Scan, func(uuid.UUID, string) []byte) (l.Transition, error)
	Issue(context.Context, uuid.UUID, uuid.UUID, []byte) error
	Pending(context.Context) ([]l.Transition, error)
	Synced(context.Context, uuid.UUID) error
	Points(context.Context, string) ([]domain.Point, error)
	Point(context.Context, uuid.UUID) (domain.Point, error)
	List(context.Context, uuid.UUID) ([]domain.Shipment, error)
	Get(context.Context, uuid.UUID, uuid.UUID) (domain.Shipment, error)
	Tracking(context.Context, uuid.UUID, uuid.UUID) ([]domain.Track, error)
}

type Orders interface {
	Complete(context.Context, l.Transition) error
}

type Service struct {
	Repository
	orders Orders
	secret []byte
}

func New(repo Repository, orders Orders, secret string) *Service {
	return &Service{repo, orders, []byte(secret)}
}

func (s *Service) Fulfill(ctx context.Context, f order.Fulfillment) error {
	if err := domain.Validate(f); err != nil {
		return err
	}
	return s.Repository.Create(ctx, f)
}

func (s *Service) digest(id uuid.UUID, code string) []byte {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write(id[:])
	mac.Write([]byte(code))
	return mac.Sum(nil)
}

func (s *Service) PickupCode(ctx context.Context, user, id uuid.UUID) (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	code := fmt.Sprintf("%06d", n)
	if err = s.Issue(ctx, user, id, s.digest(id, code)); err != nil {
		return "", err
	}
	return code, nil
}

func (s *Service) Scan(ctx context.Context, loc uuid.UUID, in domain.Scan) (l.Transition, error) {
	if in.ID == uuid.Nil || in.Barcode == "" || in.Operation == "" {
		return l.Transition{}, domain.Invalid
	}
	e, err := s.Repository.Scan(ctx, loc, in, s.digest)
	if err == nil && e.To == l.Delivered {
		s.notify(ctx, e)
	}
	return e, err
}

func (s *Service) notify(ctx context.Context, e l.Transition) {
	err := s.orders.Complete(ctx, e)
	if err == nil {
		err = s.Synced(ctx, e.ShipmentID)
	}
	if err != nil {
		slog.Warn("will retry handover", "order_id", e.OrderID, "error", err)
	}
}

func (s *Service) Retry(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			batch, err := s.Pending(ctx)
			if err != nil {
				slog.Error("read pending deliveries", "error", err)
				continue
			}
			for _, e := range batch {
				if ctx.Err() != nil {
					return
				}
				s.notify(ctx, e)
			}
		}
	}
}
