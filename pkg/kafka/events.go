package kafka

type EventType string

const (
	// Socket events (friend-to-friend or chat participants)
	RequestFriend = "request-friend"
	AcceptFriend  = "accept-friend"
	RejectAccept  = "reject-accept"
	RejectRequest = "reject-request"
	RemoveFriend  = "remove-friend"
	SendMessage   = "send-message"

	// Broadcast events (to all interested services)
	RegisterUser  = "register-user"
	AvatarUpdated = "avatar-updated"
)
