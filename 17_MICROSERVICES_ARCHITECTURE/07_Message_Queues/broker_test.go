package mq

import "testing"

func TestPubSubBroker(t *testing.T) {
	b := NewPubSubBroker()
	sub1 := b.Subscribe("orders", 2)
	sub2 := b.Subscribe("orders", 2)
	b.Publish("orders", "order-101")
	if <-sub1 != "order-101" || <-sub2 != "order-101" {
		t.Fatal("subscribers did not receive expected message")
	}
}
