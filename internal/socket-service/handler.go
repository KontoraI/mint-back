package socket

import (
	"errors"
	"log"
	"strings"

	"github.com/IBM/sarama"
	"github.com/KontoraI/mint-back/pkg/kafka"
	"github.com/KontoraI/mint-back/pkg/models"
	"github.com/redis/go-redis/v9"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

func onAnyEvent(producer sarama.SyncProducer, client *socketio.Socket, rdb *redis.Client) func(...any) {
	return func(args ...any) {

		if len(args) == 0 {
			return
		}

		event, ok := args[0].(string)
		if !ok {
			return
		}

		ctxAny := client.Data()
		ctx := ctxAny.(*SocketContext)

		if event == "disconnect" || event == "error" {
			return
		}

		service, eventName, err := parseEventName(event)
		if err != nil {
			client.Emit("error", "invalid event format")
			return
		}

		payload := args[1:]

		var data any
		if len(payload) > 0 {
			data = payload[0]
		}

		log.Printf(
			"user=%d service=%s event=%s payload=%v",
			ctx.UserID,
			service,
			eventName,
			data,
		)

		kafka.PublishEvent(producer, models.SocketEvent{
			Service:  service,
			Event:    event,
			Data:     data,
			UserID:   ctx.UserID,
			Username: ctx.Username,
		})
	}
}

func parseEventName(raw string) (string, string, error) {
	parts := strings.SplitN(raw, ":", 2)
	if len(parts) != 2 {
		return "", "", errors.New("invalid event format")
	}
	if parts[0] == "" || parts[1] == "" {
		return "", "", errors.New("invalid event format")
	}
	return parts[0], parts[1], nil
}
