package main

import (
	"context"
	"log"
	"os"
	"time"

	authserver "github.com/KontoraI/mint-back/internal/auth-service"
	"github.com/KontoraI/mint-back/internal/auth-service/consumer"
	"github.com/KontoraI/mint-back/internal/auth-service/handler"
	"github.com/KontoraI/mint-back/internal/auth-service/repository"
	"github.com/KontoraI/mint-back/internal/auth-service/service"
	"github.com/KontoraI/mint-back/pkg/kafka"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/spf13/viper"
)

const (
	topic  = "auth"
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

	repo := repository.NewRepository(db)

	service := service.NewService(repo)

	producer, err := kafka.GetSyncProducer([]string{broker})
	if err != nil {
		log.Fatal(err)
	}

	kafkaConsumer, err := kafka.GetConsumer([]string{broker})
	if err != nil {
		log.Fatal(err)
	}

	kafka.CreateTopic(broker, "auth-service")
	kafka.CreateTopic(broker, "user-service")

	h := handler.NewHandler(service, producer)

	// Listen to user-service events (avatar updates)
	go consumer.StartConsumer(kafkaConsumer, h, "user-service", 0)

	authserver.RunServer(":"+viper.GetString("port"), h)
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
