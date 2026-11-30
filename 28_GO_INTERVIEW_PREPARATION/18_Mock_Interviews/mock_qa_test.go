package gomock

import (
	"slices"
	"testing"
)

func TestAlternatingOddEven(t *testing.T) {
	got := AlternatingOddEven(6)
	want := []int{1, 2, 3, 4, 5, 6}
	if !slices.Equal(got, want) {
		t.Fatalf("want %v, got %v", want, got)
	}
}
