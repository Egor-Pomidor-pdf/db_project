package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"

	l "github.com/meindokuse/cloud-drive/common/events/logistic"
	"github.com/meindokuse/cloud-drive/common/events/order"
)

var (
	Invalid     = errors.New("invalid request")
	NotFound    = errors.New("not found")
	Forbidden   = errors.New("wrong location")
	Conflict    = errors.New("conflicting operation")
	InvalidCode = errors.New("invalid or expired pickup code")
	Limited     = errors.New("rate limit exceeded")
)

const Handover = "HANDOVER"

type Scan struct {
	ID        uuid.UUID `json:"scan_id"`
	Barcode   string    `json:"barcode"`
	Operation string    `json:"operation"`
	Code      string    `json:"pickup_code"`
}

type Shipment struct {
	ID        uuid.UUID               `json:"id"`
	OrderID   uuid.UUID               `json:"order_id"`
	Warehouse uuid.UUID               `json:"warehouse_id"`
	Point     uuid.UUID               `json:"pickup_point_id"`
	Barcode   string                  `json:"barcode"`
	Status    string                  `json:"status"`
	Version   int64                   `json:"version"`
	Items     []order.FulfillmentItem `json:"items,omitempty"`
}

type Point struct {
	ID      uuid.UUID `json:"id"`
	City    string    `json:"city"`
	Address string    `json:"address"`
	Hours   string    `json:"work_hours"`
	Active  bool      `json:"is_active"`
}

type Track struct {
	Operation string    `json:"operation"`
	Status    string    `json:"status"`
	Location  uuid.UUID `json:"location_id"`
	At        time.Time `json:"occurred_at"`
	Version   int64     `json:"version"`
}

func Validate(f order.Fulfillment) error {
	if f.EventID == uuid.Nil || f.OrderID == uuid.Nil || f.UserID == uuid.Nil || f.WarehouseID == uuid.Nil || f.PickupPointID == uuid.Nil || len(f.Items) == 0 || f.OccurredAt.IsZero() {
		return Invalid
	}
	seen := map[uuid.UUID]bool{}
	for _, i := range f.Items {
		if i.OrderItemID == uuid.Nil || seen[i.OrderItemID] || i.Article == uuid.Nil || i.Quantity <= 0 || i.VariantID <= 0 {
			return Invalid
		}
		seen[i.OrderItemID] = true
	}
	return nil
}

var operations = map[string]struct {
	from, to string
	atPoint  bool
}{
	"START_PROCESSING":  {l.Created, l.Processing, false},
	"CONFIRM_PACKING":   {l.Processing, l.Packed, false},
	"DISPATCH":          {l.Packed, l.Transit, false},
	"RECEIVE_AT_PICKUP": {l.Transit, l.Ready, true},
	Handover:            {l.Ready, l.Delivered, true},
}

func (s Shipment) Next(location uuid.UUID, operation string) (l.Transition, error) {
	op, ok := operations[operation]
	if !ok {
		return l.Transition{}, Invalid
	}
	expected := s.Warehouse
	if op.atPoint {
		expected = s.Point
	}
	if location != expected {
		return l.Transition{}, Forbidden
	}
	if s.Status != op.from {
		return l.Transition{}, Conflict
	}
	return s.Event(op.to), nil
}

func (s Shipment) Event(status string) l.Transition {
	return l.Transition{EventID: uuid.New(), OrderID: s.OrderID, ShipmentID: s.ID, WarehouseID: s.Warehouse, PickupPointID: s.Point, Version: s.Version + 1, From: s.Status, To: status, OccurredAt: time.Now().UTC().Truncate(time.Microsecond)}
}
