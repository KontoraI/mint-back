package handler

import (
	"github.com/KontoraI/mint-back/pkg/constants"
	"github.com/KontoraI/mint-back/pkg/models"
	commonpb "github.com/KontoraI/mint-back/pkg/proto/common"
	userpb "github.com/KontoraI/mint-back/pkg/proto/user"
	"github.com/gin-gonic/gin"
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

	userID := c.MustGet(constants.UserCtx).(int)
	resp, err := h.services.User.GetFriendsOut(c.Request.Context(), &userpb.GetFriendsListRequest{
		UserId: int64(userID),
	})
	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.JSON(200, FriendsResponse{
		Friends: getFriendsWithURL(resp.Friends),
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
	userID := c.MustGet(constants.UserCtx).(int)
	resp, err := h.services.User.GetFriendsIn(c.Request.Context(), &userpb.GetFriendsListRequest{
		UserId: int64(userID),
	})

	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.JSON(200, FriendsResponse{
		Friends: getFriendsWithURL(resp.Friends),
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

	userID := c.MustGet(constants.UserCtx).(int)

	resp, err := h.services.User.GetFriendsList(c.Request.Context(), &userpb.GetFriendsListRequest{
		UserId: int64(userID),
	})

	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.JSON(200, FriendsResponse{
		Friends: getFriendsWithURL(resp.Friends),
	})
}

func getFriendsWithURL(protoFriends []*commonpb.User) []models.User {

	respFriends := make([]models.User, len(protoFriends))

	for i, friend := range protoFriends {
		respFriends[i] = *models.MapProtoToUser(friend)
	}

	return respFriends

}
