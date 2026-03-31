package handler

import (
	"net/http"
	"strconv"

	"github.com/KontoraI/mint-back/pkg/constants"
	"github.com/KontoraI/mint-back/pkg/errdefs"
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

	chatID := c.Param(constants.ChatID)
	if chatID == "" {
		newErrorResponse(c, http.StatusBadRequest, errdefs.ErrWrongChatID.Error())
		return
	}

	userID := c.MustGet(constants.UserCtx).(int)
	chatId, err := strconv.Atoi(chatID)
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, err.Error())
	}

	resp, err := h.services.Chat.SendMessage(c.Request.Context(), &chatpb.SendMessageRequest{
		Title:      input.Title,
		FromUserId: int64(userID),
		ChatId:     int64(chatId),
	})

	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.JSON(http.StatusCreated, SendMessageRsponse{
		Message: *models.MapProtoToMessage(resp.Message),
	})
}

func (h *Handler) getUsersChats(c *gin.Context) {
	userID := c.MustGet(constants.UserCtx).(int)

	resp, err := h.services.Chat.GetUserChats(c.Request.Context(), &chatpb.GetUserChatsRequest{
		UserId: int64(userID),
	})

	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.JSON(http.StatusOK, GetUsersChatsResponse{
		Chats: chatsFromProto(resp.Chats),
	})
}

func (h *Handler) getChatMessages(c *gin.Context) {
	chatID := c.Param(constants.ChatID)
	if chatID == "" {
		newErrorResponse(c, http.StatusBadRequest, errdefs.ErrWrongChatID.Error())
		return
	}

	chatId, err := strconv.Atoi(chatID)
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, err.Error())
	}

	resp, err := h.services.Chat.GetChatMessages(c.Request.Context(), &chatpb.GetChatMessagesRequest{
		ChatId: int64(chatId),
	})

	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.JSON(http.StatusOK, GetChatMessagesRespomse{
		Messages: messagesFromProto(resp.Messages),
	})
}

func (h *Handler) joinChat(c *gin.Context) {
	chatID := c.Param(constants.ChatID)
	if chatID == "" {
		newErrorResponse(c, http.StatusBadRequest, errdefs.ErrWrongChatID.Error())
		return
	}

	chatId, err := strconv.ParseInt(chatID, 10, 64)
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, err.Error())
	}

	userID := c.MustGet(constants.UserCtx).(int)

	resp, err := h.services.Chat.JoinChat(c.Request.Context(), &chatpb.JoinChatRequest{
		UserId: int64(userID),
		ChatId: chatId,
	})

	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.JSON(http.StatusOK, JoinChatResponse{
		Chat: *models.MapProtoToChat(resp.Chat),
	})

}

func chatsFromProto(chats []*chatpb.Chat) models.Chats {
	newChats := make(models.Chats, len(chats))

	for _, v := range chats {
		newChats = append(newChats, *models.MapProtoToChat(v))
	}

	return newChats
}

func messagesFromProto(messages []*chatpb.Message) models.Messages {
	newMessages := make(models.Messages, len(messages))

	for _, v := range messages {
		newMessages = append(newMessages, models.MapProtoToMessage(v))
	}

	return newMessages
}
