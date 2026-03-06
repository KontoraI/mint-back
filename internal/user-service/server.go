package userserver

import (
	"net"

	"log"

	"github.com/KontoraI/mint-back/internal/user-service/handler"
	userpb "github.com/KontoraI/mint-back/pkg/proto/user"
	"google.golang.org/grpc"
)

type Server struct {
	userpb.UnimplementedUserServiceServer
}

func NewServer() *Server {
	return &Server{}
}

func RunServer(port string, handler *handler.Handler) {

	lis, err := net.Listen("tcp", port)

	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	userpb.RegisterUserServiceServer(grpcServer, handler)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}

	log.Printf("gRPC сервер слушает порт %s\n", port)
}
