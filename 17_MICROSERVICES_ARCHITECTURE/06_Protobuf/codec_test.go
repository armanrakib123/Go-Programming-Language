package protobufdemo

import "testing"

func TestVarintFrameRoundTrip(t *testing.T) {
	frame := EncodeVarintFrame(1, []byte("ORD-55"))
	tag, payload, err := DecodeVarintFrame(frame)
	if err != nil || tag != 1 || string(payload) != "ORD-55" {
		t.Fatalf("roundtrip mismatch: tag=%d payload=%s err=%v", tag, payload, err)
	}
}
