package models

import (
	"fmt"

	"github.com/KontoraI/mint-back/pkg/constants"
	commonpb "github.com/KontoraI/mint-back/pkg/proto/common"
)

type User struct {
	ID           int    `json:"id" db:"id"`
	Username     string `json:"username" db:"username"`
	PasswordHash string `json:"-"`
	AvatarPath   string `json:"avatar_path" db:"avatar_path"`
	EncryptedKey string `json:"encrypted_key" db:"encrypted_key"`
	PublicKey    string `json:"public_key" db:"public_key"`
	ServerSalt   string `json:"server_salt" db:"server_salt"`
	ClientSalt   string `json:"client_salt" db:"client_salt"`
}

func getUserWithURL(protoUser *commonpb.User) User {
	var user User
	if protoUser.AvatarPath != "" {
		protoUser.AvatarPath = fmt.Sprintf("%s/%s/%s", constants.S3Endpoint, constants.S3Bucket, protoUser.AvatarPath)
	}
	user.ID = int(protoUser.Id)
	user.Username = protoUser.Username

	return user
}

func MapUserToProto(u *User) *commonpb.User {
	if u == nil {
		return nil
	}

	return &commonpb.User{
		Id:         int64(u.ID),
		Username:   u.Username,
		AvatarPath: u.AvatarPath,
	}
}

func MapProtoToUser(pb *commonpb.User) *User {
	if pb == nil {
		return nil
	}

	user := getUserWithURL(pb)
	return &user

}
