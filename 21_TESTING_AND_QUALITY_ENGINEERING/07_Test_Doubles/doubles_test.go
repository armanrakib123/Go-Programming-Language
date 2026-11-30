package testdoubles

import "testing"

func TestSpySender(t *testing.T) {
	spy := &SpySender{}
	spy.Send("user@google.com", "hi")
	if spy.SentCount != 1 || spy.LastTo != "user@google.com" {
		t.Fatalf("unexpected spy state: %+v", spy)
	}
}
