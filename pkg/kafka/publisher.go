package kafka

import (
	"log"

	"github.com/IBM/sarama"
	"github.com/KontoraI/mint-back/pkg/models"
)

func PublishBroadcastEvent(
	producer sarama.SyncProducer,
	eventType EventType,
	data map[string]interface{},
) error {
	var topics []string

	switch eventType {
	case AvatarUpdated:
		topics = []string{"auth-service", "chat-service"}
	case RegisterUser:
		topics = []string{"auth-service", "chat-service"}
	default:
		log.Printf("unknown broadcast event type: %s", eventType)
		return nil
	}

	for _, topic := range topics {
		event := models.SocketEvent{
			Service: topic,
			Event:   string(eventType),
			Data:    data,
		}

		if err := PublishEvent(producer, event); err != nil {
			log.Printf("failed to publish to %s: %s", topic, err)
			return err
		}
	}

	return nil
}
