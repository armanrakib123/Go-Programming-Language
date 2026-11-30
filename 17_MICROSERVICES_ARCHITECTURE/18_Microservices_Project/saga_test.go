package microservicesproject

import (
	"context"
	"errors"
	"testing"
)

func TestRunSagaCompensation(t *testing.T) {
	var log []string
	steps := []Step{
		{
			Name:       "ReserveInventory",
			Do:         func(context.Context) error { log = append(log, "do:inv"); return nil },
			Compensate: func(context.Context) error { log = append(log, "undo:inv"); return nil },
		},
		{
			Name: "ChargePayment",
			Do:   func(context.Context) error { return errors.New("insufficient funds") },
		},
	}

	if err := RunSaga(context.Background(), steps); err == nil {
		t.Fatal("expected saga error")
	}
	if len(log) != 2 || log[0] != "do:inv" || log[1] != "undo:inv" {
		t.Fatalf("unexpected compensation log: %v", log)
	}
}
