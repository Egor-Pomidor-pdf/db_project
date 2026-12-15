package order

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Egor-Pomidor-pdf/db_project/order-service/internal/domain"
)

type quoteFunc func(context.Context, []int64) (map[int64]domain.Quote, error)

func (f quoteFunc) Quote(ctx context.Context, ids []int64) (map[int64]domain.Quote, error) {
	return f(ctx, ids)
}

type recordCreate struct {
	Repository
	create func(*domain.Order) error
}

func (r recordCreate) CreateWithOutbox(_ context.Context, o *domain.Order) error { return r.create(o) }

func TestProductQuoteBeforeCreate(t *testing.T) {
	for _, scenario := range []string{"success", "unavailable", "missing variant", "amount overflow"} {
		t.Run(scenario, func(t *testing.T) {
			quoted := false
			written := false
			article := uuid.New()
			product := quoteFunc(func(_ context.Context, ids []int64) (map[int64]domain.Quote, error) {
				if quoted || len(ids) != 2 || ids[0] != 10 || ids[1] != 20 {
					t.Fatalf("expected one batch, got %v", ids)
				}
				quoted = true
				result := map[int64]domain.Quote{10: {Article: article, Price: 150}, 20: {Article: uuid.New(), Price: 250}}
				switch scenario {
				case "unavailable":
					return nil, errors.New("product unavailable")
				case "missing variant":
					delete(result, 20)
				case "amount overflow":
					result[20] = domain.Quote{Article: article, Price: domain.MaxTotal}
				}
				return result, nil
			})
			store := recordCreate{create: func(o *domain.Order) error {
				if !quoted || o.Total != 550 || o.Items[0].Article != article {
					t.Fatal("invalid price snapshot")
				}
				written = true
				return nil
			}}
			_, err := New(product, store, uuid.New(), nil, time.Second).Create(context.Background(), uuid.New(), uuid.New(), []domain.Line{{VariantID: 10, Quantity: 2}, {VariantID: 20, Quantity: 1}})
			if !quoted || (err == nil) != (scenario == "success") || written != (scenario == "success") {
				t.Fatalf("written=%v err=%v", written, err)
			}
		})
	}
}
