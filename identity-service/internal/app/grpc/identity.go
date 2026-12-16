package grpc

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	identityv1 "github.com/Egor-Pomidor-pdf/db_project/common/api/identity/v1"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/app/middleware"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/application/service/auth/introspect"
)

type sessions interface {
	Introspect(context.Context, string) (*introspect.Result, error)
}

type points interface {
	HasPoint(context.Context, uuid.UUID, uuid.UUID) (bool, error)
}

type Handler struct {
	identityv1.UnimplementedIdentityServer
	sessions sessions
	points   points
}

func New(s sessions, p points) *Handler { return &Handler{sessions: s, points: p} }

func (h *Handler) user(ctx context.Context) (uuid.UUID, error) {
	headers := metadata.ValueFromIncomingContext(ctx, "authorization")
	var token string
	if len(headers) == 1 {
		token = middleware.BearerToken(headers[0])
	}
	if token == "" {
		return uuid.Nil, status.Error(codes.Unauthenticated, "bearer token required")
	}
	result, err := h.sessions.Introspect(ctx, token)
	if err != nil {
		return uuid.Nil, status.Error(codes.Unavailable, "session check failed")
	}
	if !result.Active {
		return uuid.Nil, status.Error(codes.Unauthenticated, "inactive session")
	}
	id, err := uuid.Parse(result.UserID)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, status.Error(codes.Internal, "invalid session subject")
	}
	return id, nil
}

func (h *Handler) Validate(ctx context.Context, _ *emptypb.Empty) (*identityv1.ValidateResponse, error) {
	user, err := h.user(ctx)
	if err != nil {
		return nil, err
	}
	return &identityv1.ValidateResponse{UserId: user.String()}, nil
}

func (h *Handler) HasPoint(ctx context.Context, req *identityv1.HasPointRequest) (*identityv1.HasPointResponse, error) {
	user, err := h.user(ctx)
	if err != nil {
		return nil, err
	}
	point, err := uuid.Parse(req.GetPickupPointId())
	if err != nil || point == uuid.Nil {
		return nil, status.Error(codes.InvalidArgument, "invalid pickup point")
	}
	saved, err := h.points.HasPoint(ctx, user, point)
	if err != nil {
		return nil, status.Error(codes.Unavailable, "point lookup failed")
	}
	return &identityv1.HasPointResponse{Saved: saved}, nil
}
