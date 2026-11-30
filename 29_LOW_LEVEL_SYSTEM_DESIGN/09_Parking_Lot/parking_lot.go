package parkinglot

import (
	"errors"
	"sync"
)

type VehicleSize int

const (
	Motorcycle VehicleSize = iota + 1
	Compact
	Large
)

type Spot struct {
	ID       string
	Size     VehicleSize
	Occupied bool
}

type ParkingLot struct {
	mu    sync.Mutex
	spots []*Spot
}

func NewParkingLot(spots []*Spot) *ParkingLot { return &ParkingLot{spots: spots} }

func (p *ParkingLot) Park(vSize VehicleSize) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, s := range p.spots {
		if !s.Occupied && s.Size >= vSize {
			s.Occupied = true
			return s.ID, nil
		}
	}
	return "", errors.New("parking full for this vehicle size")
}

func (p *ParkingLot) Leave(spotID string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, s := range p.spots {
		if s.ID == spotID && s.Occupied {
			s.Occupied = false
			return true
		}
	}
	return false
}
