package migrations

import "testing"

func TestRunnerApplyAll(t *testing.T) {
	r := NewRunner()
	migs := []Migration{
		{Version: 2, Name: "add_index"},
		{Version: 1, Name: "create_users"},
	}
	first := r.ApplyAll(migs)
	if len(first) != 2 || first[0] != 1 || first[1] != 2 {
		t.Fatalf("expected [1 2], got %v", first)
	}
	second := r.ApplyAll(migs)
	if len(second) != 0 {
		t.Fatalf("expected idempotent 0 applied, got %v", second)
	}
}
