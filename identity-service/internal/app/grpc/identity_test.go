package grpc

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	identityv1 "github.com/Egor-Pomidor-pdf/db_project/common/api/identity/v1"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/auth/introspect"
)

type account struct{ user, point uuid.UUID }

func (a account) Introspect(_ context.Context, token string) (*introspect.Result, error) {
	if token == "offline" {
		return nil, errors.New("redis unavailable")
	}
	return &introspect.Result{Active: token == "valid", UserID: a.user.String()}, nil
}

func (a account) HasPoint(_ context.Context, user, point uuid.UUID) (bool, error) {
	return user == a.user && point == a.point, nil
}

func TestSessionAndPickupOwnership(t *testing.T) {
	a := account{uuid.New(), uuid.New()}
	h := New(a, a)
	for _, tc := range []struct {
		auth string
		want codes.Code
	}{{"", codes.Unauthenticated}, {"Basic valid", codes.Unauthenticated}, {"Bearer revoked", codes.Unauthenticated}, {"Bearer offline", codes.Unavailable}, {"Bearer valid", codes.OK}} {
		ctx := metadata.NewIncomingContext(t.Context(), metadata.Pairs("authorization", tc.auth, "x-account-id", uuid.NewString()))
		user, err := h.Validate(ctx, &emptypb.Empty{})
		if status.Code(err) != tc.want || (err == nil && user.UserId != a.user.String()) {
			t.Fatalf("%q: user=%v err=%v", tc.auth, user, err)
		}
		for _, id := range []uuid.UUID{a.point, uuid.New()} {
			res, err := h.HasPoint(ctx, &identityv1.HasPointRequest{PickupPointId: id.String()})
			if status.Code(err) != tc.want || (err == nil && res.Saved != (id == a.point)) {
				t.Fatalf("%q: point=%v err=%v", tc.auth, res, err)
			}
		}
	}
}
