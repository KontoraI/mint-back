package handler

import (
	"github.com/IBM/sarama"
	"github.com/foruww/mint-back/internal/auth-service/service"
	authpb "github.com/foruww/mint-back/pkg/proto/auth"
)

type Handler struct {
	services *service.Service
	authpb.UnimplementedAuthServiceServer
	producer sarama.SyncProducer
}

func NewHandler(services *service.Service, producer sarama.SyncProducer) *Handler {
	return &Handler{services: services, producer: producer}
}
