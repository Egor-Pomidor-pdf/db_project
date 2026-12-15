package messagebus

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/segmentio/kafka-go"

	"github.com/Egor-Pomidor-pdf/db_project/common/bus"
	"github.com/Egor-Pomidor-pdf/db_project/common/events/order"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/application/service/shipment"
	"github.com/Egor-Pomidor-pdf/db_project/logistic-gateway/internal/domain"
)

func Fulfillment(svc *shipment.Service) bus.Handler {
	return func(ctx context.Context, m kafka.Message) error {
		var f order.Fulfillment
		if bus.Kind(m) != order.FulfillmentRequested || json.Unmarshal(m.Value, &f) != nil {
			return bus.Reject(domain.Invalid)
		}
		err := svc.Fulfill(ctx, f)
		if errors.Is(err, domain.Invalid) || errors.Is(err, domain.Conflict) {
			return bus.Reject(err)
		}
		return err
	}
}
