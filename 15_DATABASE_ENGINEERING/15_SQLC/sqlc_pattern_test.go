package sqlcpattern

import (
	"context"
	"testing"
)

func TestInMemoryQueries(t *testing.T) {
	q := &InMemoryQueries{Orders: map[int64]Order{10: {ID: 10, TotalCents: 4500}}}
	o, err := q.GetOrderByID(context.Background(), 10)
	if err != nil || o.TotalCents != 4500 {
		t.Fatalf("unexpected: %+v %v", o, err)
	}
}
