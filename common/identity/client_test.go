package identity

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"

	identityv1 "github.com/Egor-Pomidor-pdf/db_project/common/api/identity/v1"
)

type testIdentity struct {
	identityv1.UnimplementedIdentityServer
	sessions map[string]uuid.UUID
}

func (s testIdentity) Validate(ctx context.Context, _ *emptypb.Empty) (*identityv1.ValidateResponse, error) {
	headers := metadata.ValueFromIncomingContext(ctx, "authorization")
	if len(headers) != 1 {
		return nil, status.Error(codes.Unauthenticated, "expected one token")
	}
	if _, ok := ctx.Deadline(); !ok {
		return nil, status.Error(codes.InvalidArgument, "missing deadline")
	}
	if headers[0] == "Bearer offline" {
		return nil, status.Error(codes.Unavailable, "offline")
	}
	id, ok := s.sessions[headers[0]]
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "unknown token")
	}
	return &identityv1.ValidateResponse{UserId: id.String()}, nil
}

func TestSharedConnectionKeepsSessionsSeparate(t *testing.T) {
	sessions := map[string]uuid.UUID{"Bearer first": uuid.New(), "Bearer second": uuid.New()}
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	identityv1.RegisterIdentityServer(server, testIdentity{sessions: sessions})
	go server.Serve(listener)
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:///identity", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	c := Client{conn: conn, api: identityv1.NewIdentityClient(conn), timeout: 5 * time.Second}
	defer c.Close()
	var wg sync.WaitGroup
	for token, want := range sessions {
		wg.Go(func() {
			for range 20 {
				id, err := c.User(t.Context(), token)
				if err != nil || id != want {
					t.Errorf("got %v, %v, want %v", id, err, want)
					return
				}
			}
		})
	}
	wg.Wait()
	for token, want := range map[string]error{"Bearer revoked": ErrUnauthorized, "Bearer offline": ErrUnavailable} {
		if _, err := c.User(t.Context(), token); err != want {
			t.Errorf("got %v, want %v", err, want)
		}
	}
}
