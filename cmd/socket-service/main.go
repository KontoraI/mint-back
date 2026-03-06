package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"

	"github.com/KontoraI/mint-back/internal/socket-service"
	"github.com/KontoraI/mint-back/pkg/kafka"
	"github.com/spf13/viper"
)

const (
	broker = "kafka:9092"
	topic  = "socket-server"
)

func main() {

	if err := initConfig(); err != nil {
		log.Fatalf("Fail to init config: %s", err.Error())
	}

	if err := godotenv.Load(); err != nil {
		log.Fatalf("Failed to load .env file: %s", err.Error())
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     viper.GetString("redis.addr"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       viper.GetInt("redis.db"),
	})

	// Create socket-server topic for receiving responses from other services
	kafka.CreateTopic(broker, topic)

	producer, err := kafka.GetSyncProducer([]string{broker})
	if err != nil {
		log.Fatal(err)
	}

	consumer, err := kafka.GetConsumer([]string{broker})
	if err != nil {
		log.Fatal(err)
	}

	// socket-service receives socket events from clients and publishes them to appropriate service topics
	// socket-service also listens to socket-server topic to receive responses and sends them back to clients
	srv := socket.NewSocketServer(producer, rdb)
	socket.StartConsumer(consumer, srv, rdb, topic, 0)
	socket.RunServer(srv, viper.GetString("port"))
}

func initConfig() error {
	viper.AddConfigPath("configs")
	viper.SetConfigName("config")
	return viper.ReadInConfig()
}
