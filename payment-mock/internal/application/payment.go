package application

import (
	"crypto/sha256"
	"encoding/binary"

	"github.com/Egor-Pomidor-pdf/db_project/common/events/payment"
	"github.com/google/uuid"
)

// A replay of order.created must give the same answer at a fixed percentage.
func Decide(id uuid.UUID, percent int) payment.PaymentEvent {
	digest := sha256.Sum256(id[:])
	bucket := uint64(binary.BigEndian.Uint32(digest[:])) * 100 >> 32
	result := payment.PaymentEvent{OrderId: id}
	result.Status.IsSuccess = int(bucket) < percent
	if !result.Status.IsSuccess {
		result.Status.Reason = "mock_declined"
	}
	return result
}
