package shipment

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	l "github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain/entity"
)

type scanRepo struct {
	Repository
	event  l.Transition
	err    error
	synced uuid.UUID
}

func (r *scanRepo) Scan(context.Context, uuid.UUID, entity.Scan, func(uuid.UUID, string) []byte) (l.Transition, error) {
	return r.event, r.err
}
func (r *scanRepo) Synced(_ context.Context, id uuid.UUID) error {
	r.synced = id
	return nil
}

type orderClient struct {
	notified uuid.UUID
	err      error
}

func (o *orderClient) Complete(_ context.Context, event l.Transition) error {
	o.notified = event.ShipmentID
	return o.err
}

func TestHandoverConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name, status, operation string
		scanErr, orderErr       error
		notify, sync            bool
	}{
		{"regular scan", l.Ready, "RECEIVE_AT_PICKUP", nil, nil, false, false},
		{"invalid code", l.Delivered, entity.Handover, domain.InvalidCode, nil, false, false},
		{"retry needed", l.Delivered, entity.Handover, nil, errors.New("order offline"), true, false},
		{"confirmed", l.Delivered, entity.Handover, nil, nil, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := uuid.New()
			repo := &scanRepo{event: l.Transition{ShipmentID: id, To: tc.status}, err: tc.scanErr}
			client := &orderClient{err: tc.orderErr}
			service := New(repo, client, "test")
			_, err := service.Scan(t.Context(), uuid.New(), entity.Scan{ID: uuid.New(), Barcode: "MKT-test", Operation: tc.operation})
			if !errors.Is(err, tc.scanErr) || (client.notified == id) != tc.notify || (repo.synced == id) != tc.sync {
				t.Fatalf("error=%v notification=%v synced=%v", err, client.notified, repo.synced)
			}
		})
	}
}
