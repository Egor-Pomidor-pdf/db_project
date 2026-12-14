package messagebus

import (
	"testing"

	"github.com/segmentio/kafka-go"
)

func TestPaymentRequiresExplicitOutcome(t *testing.T) {
	for _, tc := range []struct {
		status  string
		valid   bool
		success bool
	}{
		{`{"IsSuccess":true}`, true, true}, {`{"IsSuccess":false}`, true, false}, {`{}`, false, false}, {`null`, false, false},
	} {
		message := kafka.Message{Headers: []kafka.Header{{Key: "event_type", Value: []byte("payment.order-operation")}}, Value: []byte(`{"OrderId":"00000000-0000-4000-8000-000000000001","Status":` + tc.status + `}`)}
		event, err := decodePayment(message)
		if (err == nil) != tc.valid || event.Status.IsSuccess != tc.success {
			t.Errorf("%s: event=%+v err=%v", tc.status, event, err)
		}
	}
}
