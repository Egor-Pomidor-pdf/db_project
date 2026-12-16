package grpc

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	pickupv1 "github.com/Egor-Pomidor-pdf/db_project/common/api/pickup/v1"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/application/service/pickup"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain"
)

type Handler struct {
	pickupv1.UnimplementedPickupServer
	points *pickup.Service
}

func New(points *pickup.Service) *Handler { return &Handler{points: points} }

func (h *Handler) Check(ctx context.Context, req *pickupv1.CheckRequest) (*emptypb.Empty, error) {
	id, err := uuid.Parse(req.GetPickupPointId())
	if err != nil || id == uuid.Nil {
		return nil, status.Error(codes.InvalidArgument, "invalid pickup point")
	}
	p, err := h.points.Get(ctx, id)
	if errors.Is(err, domain.NotFound) || (err == nil && !p.Active) {
		return nil, status.Error(codes.NotFound, "unknown or inactive pickup point")
	}
	if err != nil {
		return nil, status.Error(codes.Unavailable, "point lookup failed")
	}
	return &emptypb.Empty{}, nil
}
