package handler

import (
	"github.com/KontoraI/mint-back/pkg/models"
)

// ## INPUTS ## \\

type SignUpInput struct {
	Username     string `json:"username" binding:"required"`
	PasswordHash string `json:"password_hash" binding:"required"`
	EncryptedKey string `json:"encrypted_key" binding:"required"`
	PublicKey    string `json:"public_key" binding:"required"`
	ServerSalt   string `json:"server_salt" binding:"required"`
	ClientSalt   string `json:"client_salt" binding:"required"`
}

type SignInInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	DeviceID string `json:"device_id" binding:"required"`
}
type RefreshTokenInput struct {
	DeviceID string `json:"device_id" binding:"required"`
}

type ConfirmAvatarURLInput struct {
	Key string `json:"key" binding:"required" example:"avatars/0_1767650528.jpg"`
}

type CreateChatRequest struct {
	Title string `json:"title" binding:"required"`
}

type SendMessageRequest struct {
	Title string `json:"title" binding:"required"`
}

// ## RESPONSES ## \\

type ErrorResponse struct {
	Error string `json:"error" example:"some error message"`
}

type AuthResponse struct {
	AccessToken  string      `json:"access_token"`
	EncryptedKey string      `json:"encrypted_key"`
	PublicKey    string      `json:"public_key"`
	User         models.User `json:"user"`
}

type RefreshResponse struct {
	AccessToken string `json:"access_token"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type ConfirmAvatarURLResponse struct {
	AvatarURL string `json:"avatar_url"`
	Message   string `json:"message"`
}

type GetAvatarUploadURLResponse struct {
	UploadURL string `json:"upload_url"`
	Key       string `json:"key" example:"avatars/0_1767650528.jpg"`
}

type FriendsResponse struct {
	Friends models.Users `json:"friends"`
}

type GetUserSaltResponse struct {
	ServerSalt string `json:"server_salt"`
	ClientSalt string `json:"client_salt"`
}

type CreateChatReponse struct {
	Chat models.Chat `json:"chat"`
}

type SendMessageRsponse struct {
	Message models.Message `json:"message"`
}

type GetUsersChatsResponse struct {
	Chats models.Chats `json:"chats"`
}

type GetChatMessagesRespomse struct {
	Messages models.Messages `json:"messages"`
}

type JoinChatResponse struct {
	Chat models.Chat `jsob:"messages"`
}
