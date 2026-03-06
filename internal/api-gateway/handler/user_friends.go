package handler

import (
	"context"
	"fmt"

	"github.com/foruww/mint-back/pkg/constants"
	userpb "github.com/foruww/mint-back/pkg/proto/user"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/metadata"
)

// GetFriendsOutList godoc
//
//	@Summary		Get User outgoing invites
//	@Description	Get list of user outgoing friends invites
//	@Tags			friend
//	@Produce		json
//	@Success		200	{object}	FriendsResponse
//	@Failure		401	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		ApiKeyAuth
//	@Router			/friend/out-list [get]
func (h *Handler) getFriendsOutList(c *gin.Context) {

	friends, err := h.services.User.GetFriendsOut(getMD(c), &userpb.GetFriendsListRequest{})
	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.JSON(200, FriendsResponse{
		Friends: getFriendsWithURL(friends.Friends),
	})
}

// GetFriendsInList godoc
//
//	@Summary		Get User incoming invites
//	@Description	Get list of user incoming friends invites
//	@Tags			friend
//	@Produce		json
//	@Success		200	{object}	FriendsResponse
//	@Failure		401	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		ApiKeyAuth
//	@Router			/friend/in-list [get]
func (h *Handler) getFriendsInList(c *gin.Context) {
	friends, err := h.services.User.GetFriendsIn(getMD(c), &userpb.GetFriendsListRequest{})

	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.JSON(200, FriendsResponse{
		Friends: getFriendsWithURL(friends.Friends),
	})
}

// GetFriendsList godoc
//
//	@Summary		Get User friends list
//	@Description	Get list of user friends
//	@Tags			friend
//	@Produce		json
//	@Success		200	{object}	FriendsResponse
//	@Failure		401	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		ApiKeyAuth
//	@Router			/friend/list [get]
func (h *Handler) getFriendsList(c *gin.Context) {

	friends, err := h.services.User.GetFriendsList(getMD(c), &userpb.GetFriendsListRequest{})

	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.JSON(200, FriendsResponse{
		Friends: getFriendsWithURL(friends.Friends),
	})
}

func getMD(c *gin.Context) context.Context {
	id := c.MustGet(constants.UserCtx).(int)

	md := metadata.Pairs("user-id", fmt.Sprintf("%d", id))

	return metadata.NewOutgoingContext(c.Request.Context(), md)
}

func getFriendsWithURL(friends []*userpb.User) []*userpb.User {
	for i := range friends {
		if friends[i].AvatarUrl != "" {
			friends[i].AvatarUrl = fmt.Sprintf("https://%s/%s/%s", endpoint, bucket, friends[i].AvatarUrl)
		}
	}

	return friends
}
