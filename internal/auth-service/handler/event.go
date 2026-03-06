package handler

import (
	"context"
	"log"

	"github.com/KontoraI/mint-back/pkg/kafka"
	"github.com/KontoraI/mint-back/pkg/models"
)

func (h *Handler) HandleEvent(ctx context.Context, ev *models.SocketEvent) {
	log.Printf("Event ev.Event=%v ev.Data=%v ev.Service=%v", ev.Event, ev.Data, ev.Service)
	switch ev.Event {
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
			log.Printf("Failed to update user avatar in auth-service: %v", err)
			return
		}
		log.Printf("User %d avatar updated successfully in auth-service", userID)

	default:
		log.Println("Unhandled event:", ev.Event)
	}
}
