package lldpatterns

import "testing"

func TestQueryBuilder(t *testing.T) {
	q := NewQueryBuilder("orders").Limit(25).Build()
	if q.Table != "orders" || q.Limit != 25 {
		t.Fatalf("unexpected query: %+v", q)
	}
}
