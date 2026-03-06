package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	_ "github.com/foruww/mint-back/docs"

	"github.com/IBM/sarama"
	"github.com/foruww/mint-back/pkg/kafka"
	"github.com/foruww/mint-back/pkg/models"
)

const (
	requestFriend = "request-friend"
	acceptFriend  = "accept-friend"
	rejectAccept  = "reject-accept"
	rejectRequest = "reject-request"
	removeFriend  = "remove-friend"
	registerUser  = "register-user"
)

func (h *Handler) HandleEvent(ctx context.Context, ev *models.SocketEvent) {
	log.Printf("Event ev.Event=%v ev.Data=%v ev.Service=%v", ev.Event, ev.Data, ev.Service)
	switch ev.Event {
	case requestFriend:
		toUserID, err := h.services.UserFriendRequests.RequestFriend(ctx, ev.Data, ev.UserID)
		if err != nil {
			log.Printf("Error processing friend request: %v", err)
			h.sendErrorToUser(ev, err.Error())
			return
		}
		if err := h.publishEvent(ctx, requestFriend, ev, toUserID); err != nil {
			log.Printf("failed to publish event: %s", err)
			return
		}
	case acceptFriend:
		toUserID, err := h.services.UserFriendRequests.AcceptFriend(ctx, ev.Data, ev.UserID)
		if err != nil {
			log.Printf("failed to send message: %s", err)
			h.sendErrorToUser(ev, err.Error())
			return
		}
		if err := h.publishEvent(ctx, acceptFriend, ev, toUserID); err != nil {
			log.Printf("failed to publish event: %s", err)
			return
		}
	case rejectAccept:
		toUserID, err := h.services.UserFriendRequests.RejectAccept(ctx, ev.Data, ev.UserID)
		if err != nil {
			log.Printf("failed to send message: %s", err)
			h.sendErrorToUser(ev, err.Error())
			return
		}
		if err := h.publishEvent(ctx, rejectAccept, ev, toUserID); err != nil {
			log.Printf("failed to publish event: %s", err)
			return
		}
	case rejectRequest:
		toUserID, err := h.services.UserFriendRequests.RejectRequest(ctx, ev.Data, ev.UserID)
		if err != nil {
			log.Printf("failed to send message: %s", err)
			h.sendErrorToUser(ev, err.Error())
			return
		}
		if err := h.publishEvent(ctx, rejectRequest, ev, toUserID); err != nil {
			log.Printf("failed to publish event: %s", err)
			return
		}
	case removeFriend:
		toUserID, err := h.services.UserFriendRequests.RemoveFriend(ctx, ev.Data, ev.UserID)
		if err != nil {
			log.Printf("failed to send message: %s", err)
			h.sendErrorToUser(ev, err.Error())
			return
		}
		if err = h.publishEvent(ctx, removeFriend, ev, toUserID); err != nil {
			log.Printf("failed to publish event: %s", err)
			return
		}
	case registerUser:
		dataMap, ok := ev.Data.(map[string]interface{})
		if !ok {
			log.Printf("wrong type: expected map, got %T", ev.Data)
			return
		}

		var userID int
		if val, ok := dataMap["id"]; ok {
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

	default:
		log.Println("Unhandled event:", ev.Event)
	}
}

func (h *Handler) publishEvent(ctx context.Context, eventName string, ev *models.SocketEvent, toUserID int) error {

	targetUsername := ev.Data.(string)
	log.Printf("Publishing event '%s' from user '%s' w ID %d \tto user '%s' w ID %d", eventName, ev.Username, ev.UserID, targetUsername, toUserID)

	getCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	clientOutID, err := h.rdb.Get(getCtx, ev.Username).Result()
	log.Printf("[REDIS][GET] username=%s socketID=%s err=%v", ev.Username, clientOutID, err)
	if err != nil {
		log.Printf("failed to get client ID from Redis: %s", err)
		return err
	}

	SocketEventOut := models.SocketEvent{ // тому кто отправляет
		Service:  "socket-server",
		Event:    fmt.Sprintf("%s-out", eventName),
		UserID:   ev.UserID,
		ClientID: clientOutID,
		Username: ev.Username,
		Data: map[string]any{
			"target": targetUsername,
		},
	}
	err = kafka.PublishEvent(h.producer, SocketEventOut)
	if err != nil {
		log.Printf("failed to publish event: %s", err)
		h.sendErrorToUser(&SocketEventOut, err.Error())
		return err
	}

	tempCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	clientInID, err := h.rdb.Get(tempCtx, targetUsername).Result()
	log.Printf("[REDIS][GET] username=%s socketID=%s err=%v", targetUsername, clientInID, err)
	if err != nil {
		log.Printf("Failed to get client ID from Redis: %s", err)
		return err
	}
	SocketEventIn := models.SocketEvent{ // тому кому отправляют
		Service:  "socket-server",
		Event:    fmt.Sprintf("%s-in", eventName),
		UserID:   toUserID,
		ClientID: clientInID,
		Username: targetUsername,
		Data: map[string]any{
			"target": ev.Username,
		},
	}
	err = kafka.PublishEvent(h.producer, SocketEventIn)
	if err != nil {
		log.Printf("Failed to send message: %s", err)
		h.sendErrorToUser(&SocketEventIn, err.Error())
		return err
	}

	return nil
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
