package grpcdemo

import (
	"net/rpc"
	"testing"
)

func TestRPCService(t *testing.T) {
	addr, closeFn, err := StartTestRPCServer()
	if err != nil {
		t.Fatal(err)
	}
	defer closeFn()

	client, err := rpc.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	var reply EchoReply
	if err := client.Call("EchoService.Echo", EchoArgs{Text: "hello"}, &reply); err != nil {
		t.Fatal(err)
	}
	if reply.Message != "gRPC-style RPC: hello" {
		t.Fatalf("got %q", reply.Message)
	}
}
