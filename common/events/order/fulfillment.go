package order

import (
	"time"

	"github.com/google/uuid"
)

const FulfillmentRequested = "order.fulfillment.requested"

type Fulfillment struct {
	EventID       uuid.UUID         `json:"event_id"`
	OrderID       uuid.UUID         `json:"order_id"`
	WarehouseID   uuid.UUID         `json:"warehouse_id"`
	PickupPointID uuid.UUID         `json:"pickup_point_id"`
	UserID        uuid.UUID         `json:"user_id"`
	Items         []FulfillmentItem `json:"items"`
	OccurredAt    time.Time         `json:"occurred_at"`
}

type FulfillmentItem struct {
	OrderItemID uuid.UUID `json:"order_item_id"`
	VariantID   int64     `json:"variant_id"`
	Article     uuid.UUID `json:"article"`
	Quantity    int64     `json:"quantity"`
}
