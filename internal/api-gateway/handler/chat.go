package handler

import (
	"net/http"

	"github.com/KontoraI/mint-back/pkg/constants"
	"github.com/KontoraI/mint-back/pkg/models"
	chatpb "github.com/KontoraI/mint-back/pkg/proto/chat"
	"github.com/gin-gonic/gin"
)

func (h *Handler) createChat(c *gin.Context) {

	var input CreateChatRequest

	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	userID := c.MustGet(constants.UserCtx).(int)

	resp, err := h.services.Chat.CreateChat(c.Request.Context(), &chatpb.CreateChatRequest{
		UserId: int64(userID),
		Title:  input.Title,
	})

	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.JSON(http.StatusCreated, CreateChatReponse{
		Chat: *models.MapProtoToChat(resp.Chat),
	})
}

func (h *Handler) sendMessage(c *gin.Context) {

	var input SendMessageRequest

	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	userID := c.MustGet(constants.UserCtx).(int)

	resp, err := h.services.Chat.SendMessage(c.Request.Context(), &chatpb.SendMessageRequest{
		ChatId:     input.ChatID,
		Title:      input.Title,
		FromUserId: int64(userID),
	})

	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.JSON(http.StatusCreated, SendMessageRsponse{
		Message: *models.MapProtoToMessage(resp.Message),
	})
}
