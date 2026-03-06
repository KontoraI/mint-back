package handler

import (
	"fmt"
	"log"

	"github.com/foruww/mint-back/pkg/kafka"
	"github.com/foruww/mint-back/pkg/models"
)

func (h *Handler) publishEvent(service string, eventName string, arg interface{}) error {

	err := kafka.PublishEvent(h.producer, models.SocketEvent{
		Service: service,
		Event:   fmt.Sprintf("%s:%s", service, eventName),
		Data:    arg,
	})

	if err != nil {
		log.Printf("failed to publish event: %s", err)
		return err
	}

	return nil
}
