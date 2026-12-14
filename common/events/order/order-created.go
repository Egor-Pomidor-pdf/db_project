package order

import (
	"github.com/google/uuid"
)

type OrderCreated struct {
	OrderId  uuid.UUID
	UserId   uuid.UUID
	Amount   float64
	ItemList []Item
}

type Item struct {
	Id      uuid.UUID
	Article uuid.UUID
	Count   int64
}

func (OrderCreated) EventType() string { return "order.created" }
