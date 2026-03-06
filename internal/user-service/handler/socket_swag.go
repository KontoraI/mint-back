//go:build swagger

package handler

import "github.com/gin-gonic/gin"

// FriendEventRequest represents the incoming socket payload
type friendEventRequest struct {
	Username string `json:"username" example:"alice"`
	Event    string `json:"event" enums:"request-friend(-in/out),accept-friend(-in/out),reject-accept(-in/out),reject-request(-in/out),remove-friend(-in/out)" example:"user:request-friend"`
}

// SocketErrorPayload represents the outgoing socket error payload
type socketErrorPayload struct {
	Message string `json:"message"`
	Action  string `json:"action"`
}

// FriendEventResponse represents the outgoing socket payload
type friendEventResponse struct {
	Target string `json:"target" example:"bob"`
}

// FriendEventDoc godoc
// @Summary		 Friend Events (Socket.io)
// @Description  WebSocket events for managing friend relations via Socket.io.
// @Description  Events are emitted from the client to the server using: `socket.emit(event, username)`.
// @Tags         socket-events
// @Accept       json
// @Produce      json
// @Param        event   path      string  true  "Event Type" Enums(request-friend, accept-friend, reject-accept, reject-request, remove-friend)
// @Param        payload body      friendEventRequest true "Event Data"
// @Success      200     {object}  friendEventResponse
// @Failure      400     {object}  socketErrorPayload
// @Security	 ApiKeyAuth
// @Router       /socket/friend/{event} [post]
func (h *Handler) FriendEventDoc(c *gin.Context) {}
