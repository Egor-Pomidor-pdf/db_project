package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	orderv1 "github.com/Egor-Pomidor-pdf/db_project/common/api/order/v1"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
	"github.com/Egor-Pomidor-pdf/db_project/order-service/internal/application/service/order"
	"github.com/Egor-Pomidor-pdf/db_project/order-service/internal/domain"
)

type deliveries struct {
	order.Repository
	got []logistic.Transition
	err error
}

func (s *deliveries) ApplyShipment(_ context.Context, e logistic.Transition) error {
	s.got = append(s.got, e)
	return s.err
}

func TestHandover(t *testing.T) {
	store := new(deliveries)
	h := New(order.New(nil, store, uuid.Nil, nil, 0), "service")
	ctx := metadata.NewIncomingContext(t.Context(), metadata.Pairs("x-service-key", "service"))
	req := &orderv1.HandoverRequest{
		EventId: uuid.NewString(), OrderId: uuid.NewString(), ShipmentId: uuid.NewString(), WarehouseId: uuid.NewString(), PickupPointId: uuid.NewString(),
		Version: 6, OccurredAt: timestamppb.New(time.Now().UTC()),
	}
	check := func(ctx context.Context, want codes.Code) {
		t.Helper()
		_, err := h.Handover(ctx, req)
		if status.Code(err) != want {
			t.Fatalf("want %v, got %v", want, err)
		}
	}
	check(t.Context(), codes.Unauthenticated)
	check(metadata.NewIncomingContext(t.Context(), metadata.Pairs("x-service-key", "wrong")), codes.Unauthenticated)
	req.Version = 5
	check(ctx, codes.InvalidArgument)
	req.Version = 6
	point := req.PickupPointId
	req.PickupPointId = "invalid"
	check(ctx, codes.InvalidArgument)
	req.PickupPointId = point
	if len(store.got) != 0 {
		t.Fatal("invalid request reached storage")
	}
	store.err = domain.ErrConflict
	check(ctx, codes.FailedPrecondition)
	store.err = nil
	check(ctx, codes.OK)
	want := logistic.Transition{
		EventID: uuid.MustParse(req.EventId), OrderID: uuid.MustParse(req.OrderId), ShipmentID: uuid.MustParse(req.ShipmentId),
		WarehouseID: uuid.MustParse(req.WarehouseId), PickupPointID: uuid.MustParse(point),
		From: logistic.Ready, To: logistic.Delivered, Version: 6, OccurredAt: req.OccurredAt.AsTime(),
	}
	if len(store.got) != 2 || store.got[0] != want || store.got[1] != want {
		t.Fatalf("unexpected transitions: %+v", store.got)
	}
}
