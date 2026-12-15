package shipment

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

	l "github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
)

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
	if err = s.repo.Issue(ctx, user, id, s.digest(id, code)); err != nil {
		return "", err
	}
	return code, nil
}

func (s *Service) notify(ctx context.Context, e l.Transition) {
	err := s.orders.Complete(ctx, e)
	if err == nil {
		err = s.repo.Synced(ctx, e.ShipmentID)
	}
	if err != nil {
		slog.Warn("will retry handover", "order_id", e.OrderID, "error", err)
	}
}

func (s *Service) RetryHandovers(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			batch, err := s.repo.Pending(ctx)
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
