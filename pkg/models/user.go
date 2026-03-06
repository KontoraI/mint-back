package models

type User struct {
	ID           int    `json:"id" db:"id"`
	Username     string `json:"username" db:"username"`
	PasswordHash string `json:"-" db:"password_hash"`
	AvatarPath   string `json:"avatar_path" db:"avatar_path"`
	EncryptedKey string `json:"encrypted_key" db:"encrypted_key"`
	PublicKey    string `json:"public_key" db:"public_key"`
	ServerSalt   string `json:"server_salt" db:"server_salt"`
	ClientSalt   string `json:"client_salt" db:"client_salt"`
}
