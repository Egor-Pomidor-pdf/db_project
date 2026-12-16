package grpc

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pickupv1 "github.com/Egor-Pomidor-pdf/db_project/common/api/pickup/v1"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/application/service/pickup"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain/entity"
)

type catalog struct {
	pickup.Repository
	active bool
	err    error
}

func (c catalog) FindByID(_ context.Context, id uuid.UUID) (entity.PickupPoint, error) {
	return entity.PickupPoint{ID: id, Active: c.active}, c.err
}

func TestCheckPickupPoint(t *testing.T) {
	for _, tc := range []struct {
		repo catalog
		want codes.Code
	}{
		{catalog{active: true}, codes.OK},
		{catalog{}, codes.NotFound},
		{catalog{err: domain.NotFound}, codes.NotFound},
		{catalog{err: errors.New("database down")}, codes.Unavailable},
	} {
		h := New(pickup.New(tc.repo))
		_, err := h.Check(t.Context(), &pickupv1.CheckRequest{PickupPointId: uuid.NewString()})
		if status.Code(err) != tc.want {
			t.Fatalf("want %v, got %v", tc.want, err)
		}
	}
}
