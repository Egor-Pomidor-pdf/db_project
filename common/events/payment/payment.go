package payment

import "github.com/google/uuid"

type PaymentEvent struct {
	OrderId uuid.UUID
	Status StatusPayment

}

type StatusPayment struct {
	IsSuccess bool
	Reason string
}

func (e PaymentEvent) EventType() string {
  return "payment.order-operation"
}