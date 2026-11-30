package dp

import "testing"

func TestDP(t *testing.T) {
	if CoinChange([]int{1, 2, 5}, 11) != 3 {
		t.Fatal("CoinChange failed")
	}
	if LengthOfLIS([]int{10, 9, 2, 5, 3, 7, 101, 18}) != 4 {
		t.Fatal("LIS failed")
	}
	if EditDistance("horse", "ros") != 3 {
		t.Fatal("EditDistance failed")
	}
}
