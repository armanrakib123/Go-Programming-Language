package sqlcpattern

import (
	"context"
	"errors"
)

// Querier `sqlc` দিয়ে জেনারেট হওয়া ইন্টারফেসের আদল—ইউনিট টেস্টে সহজে Mock করা যায়।
type Order struct {
	ID         int64
	TotalCents int64
}

type Querier interface {
	GetOrderByID(ctx context.Context, id int64) (Order, error)
}

type InMemoryQueries struct {
	Orders map[int64]Order
}

func (q *InMemoryQueries) GetOrderByID(_ context.Context, id int64) (Order, error) {
	o, ok := q.Orders[id]
	if !ok {
		return Order{}, errors.New("sql: no rows in result set")
	}
	return o, nil
}
