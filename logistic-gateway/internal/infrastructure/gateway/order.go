package gateway

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"

	orderv1 "github.com/Egor-Pomidor-pdf/db_project/common/api/order/v1"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
	"github.com/Egor-Pomidor-pdf/db_project/common/rpc"
)

type Order struct {
	conn    *grpc.ClientConn
	api     orderv1.OrderClient
	key     string
	timeout time.Duration
}

func NewOrder(addr, key string, timeout time.Duration) (*Order, error) {
	conn, err := rpc.Dial(addr)
	if err != nil {
		return nil, err
	}
	return &Order{conn: conn, api: orderv1.NewOrderClient(conn), key: key, timeout: timeout}, nil
}

func (o *Order) Close() error { return o.conn.Close() }

func (o *Order) Complete(ctx context.Context, e logistic.Transition) error {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	ctx = metadata.AppendToOutgoingContext(ctx, "x-service-key", o.key)
	_, err := o.api.Handover(ctx, &orderv1.HandoverRequest{
		EventId: e.EventID.String(), OrderId: e.OrderID.String(), ShipmentId: e.ShipmentID.String(),
		WarehouseId: e.WarehouseID.String(), PickupPointId: e.PickupPointID.String(),
		Version: e.Version, OccurredAt: timestamppb.New(e.OccurredAt),
	})
	return err
}
