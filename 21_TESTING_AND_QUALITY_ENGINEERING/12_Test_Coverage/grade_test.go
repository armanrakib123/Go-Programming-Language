package coverage

import "testing"

func TestGradeAllBranches(t *testing.T) {
	if Grade(95) != "A" || Grade(85) != "B" || Grade(60) != "C" {
		t.Fatal("branch check failed")
	}
}
