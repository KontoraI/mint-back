package kafka

import (
	"fmt"
	"log"
	"time"

	"github.com/IBM/sarama"
)

func GetConsumer(brokers []string) (sarama.Consumer, error) {
	var err error
	for i := 1; i <= maxRetries; i++ {
		consumer, err := sarama.NewConsumer(brokers, nil)
		if err == nil {
			log.Printf("Kafka Consumer: connected on attempt %d", i)
			return consumer, nil
		}
		log.Printf("Kafka Consumer (attempt %d/%d) not ready: %v", i, maxRetries, err)
		time.Sleep(retryDelay)
	}
	return nil, fmt.Errorf("kafka consumer timeout: %w", err)
}

func NewConsumer(brokers []string) (sarama.Consumer, error) {
	config := sarama.NewConfig()
	config.Consumer.Return.Errors = true
	return sarama.NewConsumer(brokers, config)
}
