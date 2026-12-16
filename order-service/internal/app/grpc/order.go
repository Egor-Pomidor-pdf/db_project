package grpc

import (
	"context"
	"crypto/subtle"
	"errors"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	orderv1 "github.com/Egor-Pomidor-pdf/db_project/common/api/order/v1"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
	"github.com/Egor-Pomidor-pdf/db_project/order-service/internal/domain"
)

type orders interface {
	ApplyShipment(context.Context, logistic.Transition) error
}

type Handler struct {
	orderv1.UnimplementedOrderServer
	orders orders
	key    string
}

func New(s orders, key string) *Handler { return &Handler{orders: s, key: key} }

func (h *Handler) Handover(ctx context.Context, req *orderv1.HandoverRequest) (*emptypb.Empty, error) {
	keys := metadata.ValueFromIncomingContext(ctx, "x-service-key")
	if h.key == "" || len(keys) != 1 || subtle.ConstantTimeCompare([]byte(keys[0]), []byte(h.key)) != 1 {
		return nil, status.Error(codes.Unauthenticated, "invalid service key")
	}
	if req.GetOccurredAt().CheckValid() != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid timestamp")
	}
	e := logistic.Transition{
		EventID: parseID(req.GetEventId()), OrderID: parseID(req.GetOrderId()),
		ShipmentID: parseID(req.GetShipmentId()), WarehouseID: parseID(req.GetWarehouseId()),
		PickupPointID: parseID(req.GetPickupPointId()), Version: req.GetVersion(),
		From: logistic.Ready, To: logistic.Delivered, OccurredAt: req.GetOccurredAt().AsTime(),
	}
	err := h.orders.ApplyShipment(ctx, e)
	switch {
	case err == nil:
		return &emptypb.Empty{}, nil
	case errors.Is(err, domain.ErrInvalid):
		return nil, status.Error(codes.InvalidArgument, "invalid handover")
	case errors.Is(err, domain.ErrNotFound):
		return nil, status.Error(codes.NotFound, "order not found")
	case errors.Is(err, domain.ErrConflict):
		return nil, status.Error(codes.FailedPrecondition, "order not ready for handover")
	default:
		return nil, status.Error(codes.Unavailable, "order update failed")
	}
}

// The application rejects a nil UUID in any transition field.
func parseID(value string) uuid.UUID {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil
	}
	return id
}
