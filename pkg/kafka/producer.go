package kafka

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/IBM/sarama"
	"github.com/KontoraI/mint-back/pkg/models"
)

func GetSyncProducer(brokers []string) (sarama.SyncProducer, error) {
	var err error
	for i := 1; i <= maxRetries; i++ {
		producer, err := sarama.NewSyncProducer(brokers, nil) // или передавай конфиг
		if err == nil {
			log.Printf("Kafka Producer: connected on attempt %d", i)
			return producer, nil
		}
		log.Printf("Kafka Producer (attempt %d/%d) not ready: %v", i, maxRetries, err)
		time.Sleep(retryDelay)
	}
	return nil, fmt.Errorf("kafka producer timeout: %w", err)
}

func NewProducer(brokers []string) (sarama.SyncProducer, error) {
	config := sarama.NewConfig()
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = 5
	config.Producer.Return.Successes = true

	return sarama.NewSyncProducer(brokers, config)
}

func PublishEvent(producer sarama.SyncProducer, event models.SocketEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	msg := &sarama.ProducerMessage{
		Topic: event.Service,
		Value: sarama.ByteEncoder(payload),
	}

	_, _, err = producer.SendMessage(msg)
	return err
}
