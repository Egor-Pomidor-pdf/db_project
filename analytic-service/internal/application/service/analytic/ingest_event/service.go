package ingest_event

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/domain/entity"
	"github.com/Egor-Pomidor-pdf/db_project/analytic-service/internal/pkg/apperr"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/analytic"
)

type Repository interface {
	Insert(context.Context, *entity.Event) error
	InsertBatch(context.Context, Batch) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

type Input = analytic.AnalyticEvent

// Execute handles manual events only. Business facts come from the service outboxes.
func (s *Service) Execute(ctx context.Context, in Input) error {
	if in.EventType == analytic.UserRegistered || in.EventType == analytic.OrderPaid {
		return fmt.Errorf("%w: event type reserved for Kafka", apperr.ErrInvalidInput)
	}
	if in.EventID == uuid.Nil {
		in.EventID = uuid.New()
	}
	e, err := entity.NewEvent(in.EventID, in.EventType, in.Service, in.UserID, string(in.Payload), in.Timestamp)
	if err != nil {
		return fmt.Errorf("%w: %v", apperr.ErrInvalidInput, err)
	}
	return s.repo.Insert(ctx, e)
}

type Registration struct {
	EventID, UserID uuid.UUID
	RegisteredAt    time.Time
}

type PaidOrder struct {
	EventID, UserID uuid.UUID
	PaidAt          time.Time
	Order           analytic.OrderPaidPayload
}

type Batch struct {
	Registrations []Registration
	Orders        []PaidOrder
}

func (b *Batch) Add(in Input) error {
	if in.EventID == uuid.Nil || in.UserID == nil || *in.UserID == uuid.Nil || in.Timestamp.IsZero() {
		return errors.New("missing event_id, user_id or timestamp")
	}
	switch {
	case in.EventType == analytic.UserRegistered && in.Service == analytic.IdentityService:
		b.Registrations = append(b.Registrations, Registration{in.EventID, *in.UserID, in.Timestamp})
	case in.EventType == analytic.OrderPaid && in.Service == analytic.OrderService:
		// A zero total is valid. Missing amounts must not be interpreted as free orders.
		payload := analytic.OrderPaidPayload{AmountKopecks: -1}
		if err := json.Unmarshal(in.Payload, &payload); err != nil {
			return err
		}
		if payload.OrderID == uuid.Nil || payload.AmountKopecks < 0 || payload.CreatedAt.IsZero() || payload.CreatedAt.After(in.Timestamp) {
			return errors.New("invalid paid order")
		}
		b.Orders = append(b.Orders, PaidOrder{in.EventID, *in.UserID, in.Timestamp, payload})
	default:
		return errors.New("unexpected event type or producer")
	}
	return nil
}

func (s *Service) ExecuteBatch(ctx context.Context, batch Batch) error {
	if len(batch.Registrations)+len(batch.Orders) == 0 {
		return nil
	}
	return s.repo.InsertBatch(ctx, batch)
}
