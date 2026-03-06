package handler

import (
	"context"
	"log"

	"github.com/foruww/mint-back/pkg/models"
	authpb "github.com/foruww/mint-back/pkg/proto/auth"
)

type UserRegisterPayload struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

func (h *Handler) SignUp(ctx context.Context, req *authpb.SignUpRequest) (res *authpb.SignUpResponse, err error) {
	var user models.User
	user, err = h.services.Authorization.SignUp(ctx, req.Username, req.PasswordHash, req.ClientSalt, req.ServerSalt, req.EncryptedKey, req.PublicKey)

	if err != nil {
		log.Printf("User: Failed to register user: %s", err.Error())
		return nil, err
	}

	h.publishEvent("user", "register-user", UserRegisterPayload{
		ID:       user.ID,
		Username: user.Username,
	})

	return &authpb.SignUpResponse{}, nil
}

func (h *Handler) GetUserSalt(ctx context.Context, req *authpb.GetUserSaltRequest) (res *authpb.GetUserSaltResponse, err error) {
	clientSalt, serverSalt, err := h.services.Authorization.GetUserSalt(ctx, req.Username)

	if err != nil {
		return nil, err
	}

	return &authpb.GetUserSaltResponse{
		ClientSalt: clientSalt,
		ServerSalt: serverSalt,
	}, nil
}

func (h *Handler) SignIn(ctx context.Context, req *authpb.SignInRequest) (res *authpb.SignInResponse, err error) {
	accessToken, refreshToken, expiresAtRefresh, user, err := h.services.Authorization.SignIn(ctx, req.Username, req.PasswordHash, req.DeviceID)

	if err != nil {
		return nil, err
	}

	return &authpb.SignInResponse{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		ExpiresAtRefresh: expiresAtRefresh,
		User: &authpb.User{
			Id:       int64(user.ID),
			Username: user.Username,
		},
		EncryptedKey: user.EncryptedKey,
		PublicKey:    user.PublicKey,
	}, nil
}

func (h *Handler) RefreshToken(ctx context.Context, req *authpb.RefreshTokenRequest) (res *authpb.RefreshTokenResponse, err error) {

	accessToken, refreshToken, expiresAtRefresh, err := h.services.Authorization.RefreshToken(ctx, req.RefreshToken, req.DeviceID)

	if err != nil {
		return nil, err
	}

	return &authpb.RefreshTokenResponse{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		ExpiresAtRefresh: expiresAtRefresh,
	}, nil
}
