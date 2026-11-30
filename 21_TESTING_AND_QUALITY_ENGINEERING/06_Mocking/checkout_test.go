package mocking

import (
	"errors"
	"testing"
)

type mockGateway struct{ shouldFail bool }

func (m mockGateway) Charge(int) error {
	if m.shouldFail {
		return errors.New("declined")
	}
	return nil
}

func TestCheckout(t *testing.T) {
	svc := &CheckoutService{gw: mockGateway{shouldFail: false}}
	if res, err := svc.Checkout(100); err != nil || res != "paid" {
		t.Fatalf("unexpected: %q %v", res, err)
	}
}
