package lldproblems

import "testing"

func TestNetBalances(t *testing.T) {
	b := NetBalances([][3]int{{1, 2, 100}, {2, 1, 40}})
	if b[1] != -60 || b[2] != 60 {
		t.Fatalf("unexpected balances: %v", b)
	}
}
