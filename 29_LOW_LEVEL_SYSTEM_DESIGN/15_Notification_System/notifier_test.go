package notifications

import "testing"

type fakeEmail struct{ sent int }

func (f *fakeEmail) Kind() string               { return "email" }
func (f *fakeEmail) Deliver(string, string) error { f.sent++; return nil }

func TestDispatcher(t *testing.T) {
	fe := &fakeEmail{}
	d := NewDispatcher(fe)
	if err := d.Send("email", "u1", "hello"); err != nil || fe.sent != 1 {
		t.Fatalf("unexpected send result: err=%v sent=%d", err, fe.sent)
	}
}
