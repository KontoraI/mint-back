package handler

import (
	"github.com/IBM/sarama"
	"github.com/KontoraI/mint-back/internal/chat-service/service"
	chatpb "github.com/KontoraI/mint-back/pkg/proto/chat"
	"github.com/redis/go-redis/v9"
)

type Handler struct {
	services *service.Service
	chatpb.UnimplementedCharServiceServer
	rdb      *redis.Client
	producer sarama.SyncProducer
}

func NewHandler(services *service.Service, rdb *redis.Client, producer sarama.SyncProducer) *Handler {
	return &Handler{services: services, producer: producer}
}
