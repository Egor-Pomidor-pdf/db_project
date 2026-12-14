package analytic

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type AnalyticEvent struct {
	EventID   uuid.UUID       `json:"event_id"`
	EventType string          `json:"event_type"`
	Service   string          `json:"service"`
	UserID    *uuid.UUID      `json:"user_id,omitempty"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	Timestamp time.Time       `json:"timestamp"`
}

const (
	UserRegistered  = "user.registered"
	OrderPaid       = "order.paid"
	IdentityService = "identity-service"
	OrderService    = "order-service"
)

// OrderPaidPayload contains the order snapshot at payment confirmation.
// The envelope timestamp is the time of the PAID status change.
type OrderPaidPayload struct {
	OrderID       uuid.UUID `json:"order_id"`
	AmountKopecks int64     `json:"amount_kopecks"`
	CreatedAt     time.Time `json:"created_at"`
}

func NewUserRegistered(userID uuid.UUID, at time.Time) AnalyticEvent {
	return AnalyticEvent{EventID: uuid.New(), EventType: UserRegistered, Service: IdentityService,
		UserID: &userID, Timestamp: at.UTC()}
}

func NewOrderPaid(userID uuid.UUID, paidAt time.Time, order OrderPaidPayload) (AnalyticEvent, error) {
	order.CreatedAt = order.CreatedAt.UTC()
	payload, err := json.Marshal(order)
	if err != nil {
		return AnalyticEvent{}, err
	}
	return AnalyticEvent{EventID: uuid.New(), EventType: OrderPaid, Service: OrderService,
		UserID: &userID, Payload: payload, Timestamp: paidAt.UTC()}, nil
}
