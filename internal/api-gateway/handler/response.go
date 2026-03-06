package handler

import (
	"log"

	"github.com/gin-gonic/gin"
)

func newErrorResponse(c *gin.Context, statusCode int, message string) {
	log.Printf("StatusCode: %d, Message: %s", statusCode, message)
	c.AbortWithStatusJSON(statusCode, ErrorResponse{
		Error: message,
	})
}
