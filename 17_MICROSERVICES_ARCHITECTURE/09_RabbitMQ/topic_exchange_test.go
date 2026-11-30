package rabbitmqdemo

import "testing"

func TestMatchTopic(t *testing.T) {
	if !MatchTopic("order.*.paid", "order.us.paid") {
		t.Fatal("expected wildcard * match")
	}
	if !MatchTopic("payment.#", "payment.stripe.succeeded") {
		t.Fatal("expected # match")
	}
	if MatchTopic("order.*.paid", "order.us.failed") {
		t.Fatal("unexpected match")
	}
}
