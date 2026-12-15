package product

import (
	"context"

	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/order-service/internal/domain"
)

type Local struct{ variants map[int64]domain.Quote }

func NewLocal() *Local {
	return &Local{variants: map[int64]domain.Quote{
		1: {Article: uuid.MustParse("10000000-0000-4000-8000-000000000001"), Price: 19900},
		2: {Article: uuid.MustParse("10000000-0000-4000-8000-000000000002"), Price: 5500},
	}}
}

func (p *Local) Quote(ctx context.Context, ids []int64) (map[int64]domain.Quote, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	result := make(map[int64]domain.Quote, len(ids))
	for _, id := range ids {
		if quote, ok := p.variants[id]; ok {
			result[id] = quote
		}
	}
	return result, nil
}
