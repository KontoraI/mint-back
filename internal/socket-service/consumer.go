package socket

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/IBM/sarama"
	"github.com/KontoraI/mint-back/pkg/models"
	"github.com/redis/go-redis/v9"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

func StartConsumer(consumer sarama.Consumer, srv *socketio.Server, rdb *redis.Client, topic string, partition int32) {
	pc, err := consumer.ConsumePartition(topic, partition, sarama.OffsetNewest)
	if err != nil {
		log.Fatalf("Failed to start Kafka consumer: %v", err)
	}

	go func() {
		defer pc.Close()

		for msg := range pc.Messages() {
			func() {
				var ev models.SocketEvent
				if err := json.Unmarshal(msg.Value, &ev); err != nil {
					log.Println("Invalid Kafka message:", err)
					return
				}

				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()

				cmd := rdb.Get(ctx, ev.Username)

				socketID, err := cmd.Result()
				log.Printf("[REDIS][GET] username=%s socketID=%s err=%v", ev.Username, socketID, err)
				if err == redis.Nil {
					log.Printf("DEBUG: Key '%s' not found in Redis", ev.Username)
				} else if err != nil {
					log.Printf("DEBUG: Redis error for key '%s': %v", ev.Username, err)
				} else {
					log.Printf("DEBUG: Fetched socket ID from Redis: [%s] (len: %d)", socketID, len(socketID))
				}

				if socketID == "" {
					return
				}

				rawSocket, ok := srv.Sockets().Sockets().Load(socketio.SocketId(socketID))
				if !ok || rawSocket == nil {
					log.Printf("Socket %s not connected", socketID)
					return
				}

				socket := rawSocket
				log.Printf("SOCKET EMIT: %s w data = %v", ev.Event, ev.Data)
				socket.Emit(ev.Event, ev.Data)
			}()
		}
	}()
}
