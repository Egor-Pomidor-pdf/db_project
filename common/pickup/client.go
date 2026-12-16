package pickup

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pickupv1 "github.com/Egor-Pomidor-pdf/db_project/common/api/pickup/v1"
	"github.com/Egor-Pomidor-pdf/db_project/common/rpc"
)

var ErrUnavailable = errors.New("logistics unavailable")
var ErrInactive = errors.New("unknown or inactive pickup point")

type Client struct {
	conn    *grpc.ClientConn
	api     pickupv1.PickupClient
	timeout time.Duration
}

func New(addr string, timeout time.Duration) (*Client, error) {
	conn, err := rpc.Dial(addr)
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn, api: pickupv1.NewPickupClient(conn), timeout: timeout}, nil
}

func (c *Client) Close() error { return c.conn.Close() }

func (c *Client) Check(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	_, err := c.api.Check(ctx, &pickupv1.CheckRequest{PickupPointId: id.String()})
	switch status.Code(err) {
	case codes.OK:
		return nil
	case codes.NotFound:
		return ErrInactive
	default:
		return ErrUnavailable
	}
}
