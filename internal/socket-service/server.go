package socket

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/IBM/sarama"

	"github.com/redis/go-redis/v9"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

func NewSocketServer(producer sarama.SyncProducer, rdb *redis.Client) *socketio.Server {
	srv := socketio.NewServer(nil, nil)

	srv.On("connection", func(args ...any) {
		client, ok := args[0].(*socketio.Socket)
		if !ok {
			return
		}

		err := authenticate(client, rdb)
		if err != nil {
			client.Emit("error", "authentication failed")
			client.Disconnect(true)
			return
		}

		socketCtx := client.Data().(*SocketContext)
		connCtx := client.Request().Context()

		go func() {
			ticker := time.NewTicker(55 * time.Minute)
			defer ticker.Stop()

			for {
				select {
				case <-connCtx.Done():
					return
				case <-ticker.C:
					rdb.Expire(context.Background(), socketCtx.Username, 1*time.Hour+5*time.Minute)
				}
			}
		}()

		client.On("disconnect", func(args ...any) {
			data := client.Data()
			if data == nil {
				return
			}

			ctx, ok := data.(*SocketContext)
			if !ok {
				return
			}

			log.Printf("User %s disconnected", ctx.Username)
		})

		client.OnAny(onAnyEvent(producer, client, rdb))

	})

	return srv
}

func RunServer(srv *socketio.Server, socketPort string) {
	log.Printf("Socket.IO server running on port %s", socketPort)
	if err := http.ListenAndServe(":"+socketPort, srv.ServeHandler(nil)); err != nil {
		log.Fatalf("Socket.IO server failed: %v", err)
	}
}
