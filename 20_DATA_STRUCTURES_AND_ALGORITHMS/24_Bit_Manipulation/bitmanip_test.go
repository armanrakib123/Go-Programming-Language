package bitmanip

import "testing"

func TestBitManip(t *testing.T) {
	if SingleNumber([]int{4, 1, 2, 1, 2}) != 4 {
		t.Fatal("SingleNumber failed")
	}
	if CountBits(0b101101) != 4 {
		t.Fatal("CountBits failed")
	}
}
