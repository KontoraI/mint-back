package models

type SocketEvent struct {
	Service  string      `json:"service"`
	Event    string      `json:"event"`
	Data     interface{} `json:"data"`
	UserID   int         `json:"user_id"`
	ClientID string      `json:"client_id"`
	Username string      `json:"username"`
}
