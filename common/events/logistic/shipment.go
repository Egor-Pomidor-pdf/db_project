package logistic

import (
	"time"

	"github.com/google/uuid"
)

const (
	ShipmentCreated = "shipment.created"
	StatusChanged   = "shipment.status.changed"
	Created         = "CREATED"
	Processing      = "PROCESSING"
	Packed          = "PACKED"
	Transit         = "IN_TRANSIT"
	Ready           = "READY_FOR_PICKUP"
	Delivered       = "DELIVERED"
)

// Handover uses the same identifiers and sequence over internal gRPC.
type Transition struct {
	EventID       uuid.UUID `json:"event_id"`
	OrderID       uuid.UUID `json:"order_id"`
	ShipmentID    uuid.UUID `json:"shipment_id"`
	WarehouseID   uuid.UUID `json:"warehouse_id"`
	PickupPointID uuid.UUID `json:"pickup_point_id"`
	From          string    `json:"from_status,omitempty"`
	To            string    `json:"to_status"`
	Version       int64     `json:"version"`
	OccurredAt    time.Time `json:"occurred_at"`
}

func (e Transition) Valid() bool {
	if e.EventID == uuid.Nil || e.OrderID == uuid.Nil || e.ShipmentID == uuid.Nil || e.WarehouseID == uuid.Nil || e.PickupPointID == uuid.Nil || e.OccurredAt.IsZero() {
		return false
	}
	stages := [...]string{"", Created, Processing, Packed, Transit, Ready, Delivered}
	return e.Version > 0 && e.Version < int64(len(stages)) && stages[e.Version-1] == e.From && stages[e.Version] == e.To
}
