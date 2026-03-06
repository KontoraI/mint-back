package handler

import (
	"github.com/IBM/sarama"
	"github.com/KontoraI/mint-back/internal/user-service/service"
	userpb "github.com/KontoraI/mint-back/pkg/proto/user"
	"github.com/redis/go-redis/v9"
)

type Handler struct {
	services *service.Service
	userpb.UnimplementedUserServiceServer
	rdb      *redis.Client
	producer sarama.SyncProducer
}

func NewHandler(services *service.Service, rdb *redis.Client, producer sarama.SyncProducer) *Handler {
	return &Handler{services: services, rdb: rdb, producer: producer}
}
