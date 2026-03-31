package handler

import (
	"context"
	"encoding/json"
	"log"
	"strconv"
	"time"

	_ "github.com/KontoraI/mint-back/docs"

	"github.com/IBM/sarama"
	"github.com/KontoraI/mint-back/pkg/kafka"
	"github.com/KontoraI/mint-back/pkg/models"
)

func (h *Handler) HandleEvent(ctx context.Context, ev *models.SocketEvent) {
	log.Printf("Event ev.Event=%v ev.Data=%v ev.Service=%v", ev.Event, ev.Data, ev.Service)
	switch ev.Event {
	case kafka.RegisterUser:
		dataMap, ok := ev.Data.(map[string]interface{})
		if !ok {
			log.Printf("wrong type: expected map, got %T", ev.Data)
			return
		}

		var userID int
		if val, ok := dataMap["user_id"]; ok {
			switch v := val.(type) {
			case float64:
				userID = int(v)
			case int:
				userID = v
			case string:
				userID, _ = strconv.Atoi(v)
			}
		}

		username, _ := dataMap["username"].(string)

		if userID == 0 || username == "" {
			log.Printf("missing data: id=%d, username=%s", userID, username)
			return
		}

		err := h.services.User.RegisterUser(ctx, username, userID)
		if err != nil {
			log.Printf("Failed to create user: %v", err)
			return
		}
		log.Printf("User %s (ID: %d) registered successfully", username, userID)

	case kafka.AvatarUpdated:
		dataMap, ok := ev.Data.(map[string]interface{})
		if !ok {
			log.Printf("wrong type: expected map, got %T", ev.Data)
			return
		}

		var userID int
		if val, ok := dataMap["user_id"]; ok {
			switch v := val.(type) {
			case float64:
				userID = int(v)
			case int:
				userID = v
			}
		}

		avatarURL, _ := dataMap["avatar_url"].(string)

		if userID == 0 {
			log.Printf("missing user_id in avatar update event")
			return
		}

		err := h.services.User.UpdateAvatar(ctx, userID, avatarURL)
		if err != nil {
			log.Printf("Failed to update user avatar: %v", err)
			return
		}
		log.Printf("User %d avatar updated successfully", userID)

	default:
		log.Println("Unhandled event:", ev.Event)
	}
}

func (h *Handler) publishMessageEvent(ev *models.SocketEvent) {
	tempCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	clientID, err := h.rdb.Get(tempCtx, ev.Username).Result()
	log.Printf("[REDIS][GET] username=%s socketID=%s err=%v", ev.Username, clientID, err)
	if err != nil {
		log.Printf("Failed to get client ID from Redis: %s", err)
	}

	ev.ClientID = clientID

	err = kafka.PublishEvent(h.producer, *ev)
	if err != nil {
		log.Printf("Failed to send message: %s", err)
		h.sendErrorToUser(ev, err.Error())
	}
}

func (h *Handler) sendErrorToUser(ev *models.SocketEvent, message string) {

	clientID, err := h.rdb.Get(context.Background(), ev.Username).Result()
	if err != nil {
		log.Println("Fail to get CLIENT ID From redis")
	}
	payload, _ := json.Marshal(models.SocketEvent{
		Service:  "socket-server",
		Event:    "error",
		UserID:   ev.UserID,
		Username: ev.Username,
		ClientID: clientID,
		Data: map[string]string{
			"message": message,
			"action":  ev.Event,
		},
	})
	log.Printf("[REDIS][GET] username=%s socketID=%s (sendErrorToUser)", ev.Username, h.rdb.Get(context.Background(), ev.Username).Val())
	h.producer.SendMessage(&sarama.ProducerMessage{
		Topic: "socket-server",
		Value: sarama.ByteEncoder(payload),
	})
}

type FriendEventRequest struct {
	ID       int    `json:"id" example:"123"`
	Username string `json:"username" example:"alice"`
}

type FriendEventResponse struct {
	Target string `json:"target" example:"bob"`
}
