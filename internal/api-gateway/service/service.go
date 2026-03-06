package service

import (
	authpb "github.com/KontoraI/mint-back/pkg/proto/auth"
	chatpb "github.com/KontoraI/mint-back/pkg/proto/chat"
	userpb "github.com/KontoraI/mint-back/pkg/proto/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Service struct {
	Auth authpb.AuthServiceClient
	User userpb.UserServiceClient
	Chat chatpb.CharServiceClient
}

func NewService(authAddr, userAddr, chatAddr string) (*Service, error) {

	authConn, err := getNewClient(authAddr)
	if err != nil {
		return nil, err
	}

	userConn, err := getNewClient(userAddr)
	if err != nil {
		return nil, err
	}

	chatConn, err := getNewClient(chatAddr)
	if err != nil {
		return nil, err
	}

	return &Service{
		Auth: authpb.NewAuthServiceClient(authConn),
		User: userpb.NewUserServiceClient(userConn),
		Chat: chatpb.NewCharServiceClient(chatConn),
	}, nil
}

func getNewClient(addr string) (*grpc.ClientConn, error) {
	return grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
}
