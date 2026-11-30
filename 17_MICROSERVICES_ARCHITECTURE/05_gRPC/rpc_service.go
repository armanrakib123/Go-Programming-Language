package grpcdemo

import (
	"net"
	"net/rpc"
)

type EchoArgs struct{ Text string }
type EchoReply struct{ Message string }

type EchoService struct{}

func (s *EchoService) Echo(args EchoArgs, reply *EchoReply) error {
	reply.Message = "gRPC-style RPC: " + args.Text
	return nil
}

func StartTestRPCServer() (addr string, closeFn func(), err error) {
	srv := rpc.NewServer()
	if err := srv.Register(&EchoService{}); err != nil {
		return "", nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	go srv.Accept(ln)
	return ln.Addr().String(), func() { _ = ln.Close() }, nil
}
