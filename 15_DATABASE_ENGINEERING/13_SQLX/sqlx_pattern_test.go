package sqlxpattern

import "testing"

func TestBindNamed(t *testing.T) {
	q, err := BindNamed([]string{"name", "email"}, map[string]any{"name": "Rafi", "email": "r@x.com"})
	if err != nil || len(q.Params) != 2 {
		t.Fatalf("unexpected error/params: %v %+v", err, q)
	}
}
