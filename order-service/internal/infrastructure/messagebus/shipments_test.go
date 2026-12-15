package messagebus

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/Egor-Pomidor-pdf/db_project/common/events/logistic"
)

func TestKafkaCannotCompleteHandover(t *testing.T) {
	e := logistic.Transition{EventID: uuid.New(), OrderID: uuid.New(), ShipmentID: uuid.New(), WarehouseID: uuid.New(), PickupPointID: uuid.New(), From: logistic.Ready, To: logistic.Delivered, Version: 6, OccurredAt: time.Now()}
	value, err := json.Marshal(e)
	if err != nil || !e.Valid() {
		t.Fatal("expected a valid handover")
	}
	m := kafka.Message{Value: value, Headers: []kafka.Header{{Key: "event_type", Value: []byte(logistic.StatusChanged)}}}
	if err = Shipments(nil)(t.Context(), m); err == nil {
		t.Fatal("accepted handover via Kafka")
	}
}
