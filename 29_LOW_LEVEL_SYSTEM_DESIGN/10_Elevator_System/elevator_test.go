package elevator

import "testing"

func TestElevatorNearestStep(t *testing.T) {
	el := &Elevator{CurrentFloor: 5}
	el.AddRequest(10)
	el.AddRequest(6)
	fl, ok := el.Step()
	if !ok || fl != 6 {
		t.Fatalf("expected floor 6 first, got %d", fl)
	}
}
