package testifypattern

import "testing"

func TestRequireEqual(t *testing.T) {
	RequireEqual(t, 200, 100+100)
}
