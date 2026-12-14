package messagebus

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/segmentio/kafka-go"

	"github.com/meindokuse/cloud-drive/common/bus"
	"github.com/meindokuse/cloud-drive/common/events/order"
	"github.com/meindokuse/cloud-drive/logistic-gateway/internal/application"
	"github.com/meindokuse/cloud-drive/logistic-gateway/internal/domain"
)

func Fulfillment(svc *application.Service) bus.Handler {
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
