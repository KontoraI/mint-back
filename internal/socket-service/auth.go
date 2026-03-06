package socket

import (
	"context"
	"log"
	"time"

	"github.com/KontoraI/mint-back/pkg/jwtutil"
	"github.com/redis/go-redis/v9"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

type SocketContext struct {
	UserID   int
	Username string
}

func authenticate(client *socketio.Socket, rdb *redis.Client) error {
	auth := client.Handshake().Auth
	token, _ := auth["token"].(string)

	log.Println("Authenticating token:", token)

	id, username, err := jwtutil.ParseToken(token)
	log.Println("Parsed user ID:", id, "username:", username)
	if err != nil {
		return err
	}

	client.SetData(&SocketContext{
		UserID:   id,
		Username: username,
	})

	socketID := string(client.Id())

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err = rdb.Set(ctx, username, socketID, time.Hour).Err()
	if err != nil {
		log.Printf("Failed to save socket ID to Redis: %v", err)
		return err
	}
	log.Printf("[REDIS][SET] username=%s socketID=%s TTL=1h", username, socketID)

	log.Printf("User %s connected with socket ID: %s", username, socketID)

	return nil
}
