package propbased

import (
	"slices"
	"testing"
	"testing/quick"
)

func TestReverseInvolutionProperty(t *testing.T) {
	prop := func(in []int) bool {
		return slices.Equal(ReverseCopy(ReverseCopy(in)), in)
	}
	if err := quick.Check(prop, nil); err != nil {
		t.Fatal(err)
	}
}
