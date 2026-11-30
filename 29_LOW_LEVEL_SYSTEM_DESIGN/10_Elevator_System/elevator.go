package elevator

type Elevator struct {
	CurrentFloor int
	Requests     []int
}

func (e *Elevator) AddRequest(floor int) { e.Requests = append(e.Requests, floor) }

// Step পরবর্তী নিকটতম রিকোয়েস্ট ফ্লোরে নিয়ে যায়।
func (e *Elevator) Step() (int, bool) {
	if len(e.Requests) == 0 {
		return e.CurrentFloor, false
	}
	bestIdx := 0
	bestDist := abs(e.Requests[0] - e.CurrentFloor)
	for i := 1; i < len(e.Requests); i++ {
		if d := abs(e.Requests[i] - e.CurrentFloor); d < bestDist {
			bestDist = d
			bestIdx = i
		}
	}
	e.CurrentFloor = e.Requests[bestIdx]
	e.Requests = append(e.Requests[:bestIdx], e.Requests[bestIdx+1:]...)
	return e.CurrentFloor, true
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
