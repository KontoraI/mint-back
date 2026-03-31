package main

import (
	"context"
	"log"
	"os"
	"time"

	chatserver "github.com/KontoraI/mint-back/internal/chat-service"
	"github.com/KontoraI/mint-back/internal/chat-service/consumer"
	"github.com/KontoraI/mint-back/internal/chat-service/handler"
	"github.com/KontoraI/mint-back/internal/chat-service/repository"
	"github.com/KontoraI/mint-back/internal/chat-service/service"
	"github.com/KontoraI/mint-back/pkg/kafka"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
)

const (
	topic  = "chat"
	broker = "kafka:9092"
)

func main() {
	if err := initConfig(); err != nil {
		log.Fatalf("Failed to initialize config: %s", err.Error())
	}

	if err := godotenv.Load(); err != nil {
		log.Fatalf("Failed to load .env file: %s", err.Error())
	}

	db := waitForDB()

	rdb := redis.NewClient(&redis.Options{
		Addr:     viper.GetString("redis.addr"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       viper.GetInt("redis.db"),
	})

	repo := repository.NewRepository(db)
	service := service.NewService(repo)

	producer, err := kafka.GetSyncProducer([]string{broker})
	if err != nil {
		log.Fatal(err)
	}

	handler := handler.NewHandler(service, rdb, producer)

	newConsumer, err := kafka.GetConsumer([]string{broker})
	if err != nil {
		log.Fatal(err)
	}

	kafka.CreateTopic(broker, topic)
	kafka.CreateTopic(broker, "user-service")
	kafka.CreateTopic(broker, "auth-service")

	// Listen to chat events, user-service events and auth-service events
	go consumer.StartConsumer(newConsumer, handler, topic, 0)
	go consumer.StartConsumer(newConsumer, handler, "user-service", 0)
	go consumer.StartConsumer(newConsumer, handler, "auth-service", 0)

	chatserver.RunServer(":"+viper.GetString("port"), handler)

	db.Close()
	rdb.Close()
	producer.Close()
}

func initConfig() error {
	viper.AddConfigPath("configs")
	viper.SetConfigName("config")
	return viper.ReadInConfig()
}

func waitForDB() *pgxpool.Pool {
	var db *pgxpool.Pool
	var err error

	maxRetries := 10

	retryDelay := 5

	for i := 0; i < maxRetries; i++ {
		db, err = repository.NewPostgresDB(context.Background(), repository.Config{
			Host:     viper.GetString("db.host"),
			Port:     viper.GetString("db.port"),
			Username: viper.GetString("db.username"),
			Password: os.Getenv("POSTGRES_PASSWORD"),
			DBName:   viper.GetString("db.dbname"),
			SSLMode:  viper.GetString("db.sslmode"),
		})

		if err == nil {

			if pingErr := db.Ping(context.Background()); pingErr == nil {
				log.Println("Database is ready")
				return db
			} else {
				log.Printf("Database is not ready yet: %s", pingErr.Error())
			}
		} else {
			log.Printf("Failed to connect to database: %s", err.Error())
		}

		log.Printf("Retrying to connect to database (%d/%d)...", i+1, maxRetries)
		time.Sleep(time.Duration(retryDelay) * time.Second)

		if db != nil {
			db.Close()
		}
	}

	log.Fatalf("Could not connect to the database after %d attempts", maxRetries)
	return nil
}
