package identity

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	identityv1 "github.com/Egor-Pomidor-pdf/db_project/common/api/identity/v1"
	"github.com/Egor-Pomidor-pdf/db_project/common/rpc"
)

var ErrUnauthorized = errors.New("unauthorized")
var ErrUnavailable = errors.New("identity unavailable")

type Client struct {
	conn    *grpc.ClientConn
	api     identityv1.IdentityClient
	timeout time.Duration
}

func New(addr string, timeout time.Duration) (*Client, error) {
	conn, err := rpc.Dial(addr)
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn, api: identityv1.NewIdentityClient(conn), timeout: timeout}, nil
}

func (c *Client) Close() error { return c.conn.Close() }

func (c *Client) request(ctx context.Context, auth string) (context.Context, context.CancelFunc) {
	return context.WithTimeout(metadata.AppendToOutgoingContext(ctx, "authorization", auth), c.timeout)
}

func clientError(err error) error {
	if status.Code(err) == codes.Unauthenticated {
		return ErrUnauthorized
	}
	return ErrUnavailable
}

func (c *Client) User(ctx context.Context, auth string) (uuid.UUID, error) {
	if auth == "" {
		return uuid.Nil, ErrUnauthorized
	}
	ctx, cancel := c.request(ctx, auth)
	defer cancel()
	res, err := c.api.Validate(ctx, &emptypb.Empty{})
	if err != nil {
		return uuid.Nil, clientError(err)
	}
	id, err := uuid.Parse(res.GetUserId())
	if err != nil || id == uuid.Nil {
		return uuid.Nil, ErrUnavailable
	}
	return id, nil
}

func (c *Client) HasPoint(ctx context.Context, auth string, id uuid.UUID) (bool, error) {
	if auth == "" {
		return false, ErrUnauthorized
	}
	ctx, cancel := c.request(ctx, auth)
	defer cancel()
	res, err := c.api.HasPoint(ctx, &identityv1.HasPointRequest{PickupPointId: id.String()})
	if err != nil {
		return false, clientError(err)
	}
	return res.GetSaved(), nil
}
