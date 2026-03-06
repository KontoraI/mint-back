package service

import (
	authpb "github.com/foruww/mint-back/pkg/proto/auth"
	userpb "github.com/foruww/mint-back/pkg/proto/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Service struct {
	Auth authpb.AuthServiceClient
	User userpb.UserServiceClient
}

func NewService(authAddr, userAddr string) (*Service, error) {

	authConn, err := grpc.NewClient(
		authAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	userConn, err := grpc.NewClient(
		userAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	return &Service{
		Auth: authpb.NewAuthServiceClient(authConn),
		User: userpb.NewUserServiceClient(userConn),
	}, nil
}
