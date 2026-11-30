package distproject

import "testing"

func TestVectorClockCausality(t *testing.T) {
	a := VectorClock{}
	a.Tick("N1")
	b := a.Clone()
	b.Tick("N2")

	if !a.HappensBefore(b) || b.HappensBefore(a) {
		t.Fatal("expected a -> b causality")
	}

	c := a.Clone()
	c.Tick("N3") // b এবং c এখন concurrent (conflict!)
	if b.HappensBefore(c) || c.HappensBefore(b) {
		t.Fatal("expected b and c to be concurrent")
	}
}
