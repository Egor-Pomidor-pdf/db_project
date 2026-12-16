package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
)

type Status string

const (
	Created    Status = "CREATED"
	Paid       Status = "PAID"
	Processing Status = "PROCESSING"
	Packed     Status = "PACKED"
	Ready      Status = "READY_FOR_PICKUP"
	InDelivery Status = "IN_DELIVERY"
	Completed  Status = "COMPLETED"
	Cancelled  Status = "CANCELLED"
)

var (
	ErrConflict         = errors.New("invalid status transition")
	ErrInvalid          = errors.New("invalid order")
	ErrVariant          = errors.New("unknown product variant")
	ErrNotFound         = errors.New("not found")
	ErrCancelledPayment = errors.New("payment succeeded for cancelled order")
)

type Line struct{ VariantID, Quantity int64 }
type Quote struct {
	Article uuid.UUID
	Price   int64 // kopecks per unit
}

type Item struct {
	ID uuid.UUID
	Line
	Quote
}

type Change struct {
	Status  Status
	At      time.Time
	Source  string
	Version int64
}

type Order struct {
	ID, UserID, PickupPointID, WarehouseID uuid.UUID
	ShipmentID                             *uuid.UUID
	Version, ShipmentVersion               int64
	Status                                 Status
	Total                                  int64
	CreatedAt                              time.Time
	Items                                  []Item
	History                                []Change
}

// Common OrderCreated.Amount is a float64. Limit kopecks to consecutive exact integers.
const MaxTotal int64 = 1<<53 - 1

func NewOrder(userID, pointID uuid.UUID, lines []Line, quotes map[int64]Quote) (*Order, error) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	o := &Order{ID: uuid.New(), UserID: userID, PickupPointID: pointID, CreatedAt: now, Status: Created, Version: 1, History: []Change{{Status: Created, At: now, Source: "api", Version: 1}}}
	for _, line := range lines {
		quote, ok := quotes[line.VariantID]
		if !ok {
			return nil, ErrVariant
		}
		if quote.Article == uuid.Nil || quote.Price < 0 {
			return nil, errors.New("invalid product quote")
		}
		if line.Quantity <= 0 || quote.Price > (MaxTotal-o.Total)/line.Quantity {
			return nil, ErrInvalid
		}
		o.Total += quote.Price * line.Quantity
		o.Items = append(o.Items, Item{ID: uuid.New(), Line: line, Quote: quote})
	}
	return o, nil
}

func (s Status) AfterPayment(success bool) (Status, error) {
	if !success {
		return s, nil
	}
	switch s {
	case Created:
		return Paid, nil
	case Paid, Processing, Packed, InDelivery, Ready, Completed:
		return s, nil
	case Cancelled:
		return s, ErrCancelledPayment
	default:
		return s, errors.New("unknown order status")
	}
}

// Shipment version 1 only binds an ID. Only gRPC can deliver version 6.
func (s Status) AfterShipment(e logistic.Transition) (Status, error) {
	if !e.Valid() {
		return s, ErrInvalid
	}
	stages := [...]Status{Paid, Paid, Processing, Packed, InDelivery, Ready, Completed}
	if s != stages[e.Version-1] {
		return s, ErrConflict
	}
	return stages[e.Version], nil
}
