package consumer

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"time"

	"github.com/IBM/sarama"
	"github.com/KontoraI/mint-back/internal/auth-service/handler"
	"github.com/KontoraI/mint-back/pkg/models"
)

func StartConsumer(consumer sarama.Consumer, h *handler.Handler, topic string, partition int32) {
	var pc sarama.PartitionConsumer
	var err error

	for i := 0; i < 10; i++ {
		pc, err = consumer.ConsumePartition(topic, partition, sarama.OffsetNewest)
		if err == nil {
			break
		}
		log.Printf("Failed to start consumer for partition %d (attempt %d/10): %v", partition, i+1, err)
		time.Sleep(time.Second * 2)
	}

	if err != nil {
		log.Fatalf("Failed to start consumer for partition %d after 10 attempts: %v", partition, err)
	}

	go func() {
		defer pc.Close()
		for msg := range pc.Messages() {
			var ev models.SocketEvent
			if err := json.Unmarshal(msg.Value, &ev); err != nil {
				log.Println("Invalid message:", err)
				continue
			}

			log.Println("Message: ", ev)

			ev.Event = strings.Split(ev.Event, ":")[1]

			h.HandleEvent(context.Background(), &ev)
		}
	}()
}
