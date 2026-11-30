package parkinglot

import "testing"

func TestParkingLot(t *testing.T) {
	lot := NewParkingLot([]*Spot{{ID: "S1", Size: Compact}, {ID: "L1", Size: Large}})
	id, err := lot.Park(Large)
	if err != nil || id != "L1" {
		t.Fatalf("expected L1, got %q %v", id, err)
	}
	if _, err := lot.Park(Large); err == nil {
		t.Fatal("expected full error for second large vehicle")
	}
	if !lot.Leave("L1") {
		t.Fatal("leave failed")
	}
}
