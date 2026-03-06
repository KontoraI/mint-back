package main

import (
	"context"
	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	_ "github.com/KontoraI/mint-back/docs"
	Mint "github.com/KontoraI/mint-back/internal/api-gateway"
	"github.com/KontoraI/mint-back/internal/api-gateway/handler"
	"github.com/KontoraI/mint-back/internal/api-gateway/service"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

// @title			MINT API
// @version		1.0
// @description	API FOR HTTP REQUEST TO MINT SERVICES
// @BasePath		/
func main() {

	if err := initConfig(); err != nil {
		log.Fatalf("Fail to init config: %s", err.Error())
	}

	if err := godotenv.Load(); err != nil {
		log.Fatalf("Failed to load .env file: %s", err.Error())
	}

	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion("ru-1"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			os.Getenv("S3_ACCESS_KEY"),
			os.Getenv("S3_SECRET_KEY"),
			"",
		)),
	)

	endpoint := "https://s3.timeweb.cloud"

	s3Client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
		o.BaseEndpoint = &endpoint
	})

	services, err := service.NewService(
		"auth-service:50051",
		"user-service:50052",
		"chat-service:50053",
	)
	if err != nil {
		log.Fatalf("Failed to init services: %v", err)
	}

	handler := handler.NewHandler(services, s3Client)

	srv := new(Mint.Server)

	if err := srv.Run(viper.GetString("port"), handler.InitRoutes()); err != nil {
		log.Fatal(err.Error())
	}
}

func initConfig() error {
	viper.AddConfigPath("configs")
	viper.SetConfigName("config")
	return viper.ReadInConfig()
}
