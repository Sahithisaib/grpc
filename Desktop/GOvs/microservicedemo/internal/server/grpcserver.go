package server

import (
	"log"
	"net"

	userv1 "github.com/yourname/microdemo/gen/user/v1"
	"google.golang.org/grpc"
)

type GRPCServer struct {
	srv *grpc.Server
	lis net.Listener
}

func NewGRPCServer(addr string, userSvc userv1.UserServiceServer) (*GRPCServer, error) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}

	s := grpc.NewServer()
	userv1.RegisterUserServiceServer(s, userSvc)

	return &GRPCServer{srv: s, lis: lis}, nil
}

func (g *GRPCServer) Start() error {
	log.Printf("gRPC listening on %s", g.lis.Addr().String())
	return g.srv.Serve(g.lis)
}

func (g *GRPCServer) Stop() {
	g.srv.GracefulStop()
}
