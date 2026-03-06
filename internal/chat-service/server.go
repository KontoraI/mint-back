package chatserver

import (
	"log"
	"net"

	"github.com/KontoraI/mint-back/internal/chat-service/handler"
	chatpb "github.com/KontoraI/mint-back/pkg/proto/chat"
	"google.golang.org/grpc"
)

type Server struct {
	chatpb.UnimplementedCharServiceServer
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

	chatpb.RegisterCharServiceServer(grpcServer, handler)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}

	log.Printf("gRPC сервер слушает порт %s\n", port)
}
