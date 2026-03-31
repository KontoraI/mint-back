package handler

import (
	"github.com/KontoraI/mint-back/internal/api-gateway/service"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Handler struct {
	services *service.Service
	s3Client *s3.Client
}

func NewHandler(services *service.Service, s3Client *s3.Client) *Handler {
	return &Handler{services, s3Client}
}

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.New()

	router.Use(newCors())

	auth := router.Group("/auth")
	{
		auth.POST("/sign-up", h.signUp)
		auth.GET("/users/:username/salt", h.getUserSalt)
		auth.POST("/sign-in", h.signIn)
		auth.POST("/refresh", h.refreshToken)
	}

	friend := router.Group("/friend", h.userIdentity)
	{
		friend.GET("/list", h.getFriendsList)
		friend.GET("/out-list", h.getFriendsOutList)
		friend.GET("/in-list", h.getFriendsInList)
	}

	user := router.Group("/user", h.userIdentity)
	{
		avatar := user.Group("/avatar")
		{
			avatar.GET("/upload-url", h.getAvatarUploadURL)
			avatar.POST("/confirm", h.confirmAvatar)
			avatar.DELETE("", h.deleteAvatar)
		}
	}

	chat := router.Group("/chat", h.userIdentity)
	{
		chat.POST("/create", h.createChat)
		chat.POST("/:chat_id/send_message", h.sendMessage)
		chat.GET("/:chat_id/messages", h.getChatMessages) // Get Chat (info + messages)
		chat.POST("/:chat_id/join", h.joinChat)           // User Join Chat by link
		chat.GET("/", h.getUsersChats)                    // Get Users Chats
		// chatAvatar := chat.Group("/:chat_id/avatar")
		// {
		// 	chatAvatar.GET("/upload-url") // Set/Update chats avatar
		// }
	}

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return router
}

func newCors() gin.HandlerFunc {
	config := cors.DefaultConfig()
	config.AllowOriginFunc = func(origin string) bool {
		return true
	}
	config.AllowCredentials = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{
		"Origin",
		"Content-Type",
		"Accept",
		"Content-Length",
		"Accept-Language",
		"Accept-Encoding",
		"Connection",
		"Authorization",
		"X-Requested-With",
	}

	return cors.New(config)
}
