package kafka

import (
	"log"
	"time"

	"github.com/IBM/sarama"
)

func CreateTopic(broker, topic string) {
	config := sarama.NewConfig()
	config.Version = sarama.DefaultVersion

	var admin sarama.ClusterAdmin
	var err error

	for i := 0; i < maxRetries; i++ {
		admin, err = sarama.NewClusterAdmin([]string{broker}, config)
		if err == nil {
			break
		}
		log.Printf("Attempt %d: Failed to create Kafka admin: %v\n", i+1, err)
		time.Sleep(retryDelay)
	}

	if admin == nil {
		log.Fatalf("Could not connect to Kafka broker at %s after retries", broker)
	}
	defer admin.Close()

	topics, err := admin.ListTopics()
	if err != nil {
		log.Fatalf("Failed to list topics: %v", err)
	}

	if _, exists := topics[topic]; exists {
		log.Printf("Topic '%s' already exists\n", topic)
		return
	}

	err = admin.CreateTopic(topic, &sarama.TopicDetail{
		NumPartitions:     1,
		ReplicationFactor: 1,
	}, false)

	if err != nil {
		if topicErr, ok := err.(*sarama.TopicError); ok && topicErr.Err == sarama.ErrTopicAlreadyExists {
			log.Printf("Topic '%s' was created by another process\n", topic)
		} else if err != sarama.ErrTopicAlreadyExists {
			log.Fatalf("Failed to create topic '%s': %v", topic, err)
		}
	}

	log.Printf("Topic '%s' created successfully\n", topic)
}