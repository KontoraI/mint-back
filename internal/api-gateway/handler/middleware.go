package handler

import (
	"net/http"
	"strings"

	"github.com/KontoraI/mint-back/pkg/constants"
	"github.com/KontoraI/mint-back/pkg/jwtutil"
	"github.com/gin-gonic/gin"
)

func (h *Handler) userIdentity(c *gin.Context) {

	header := c.GetHeader(constants.AuthorizationHeader)
	if header == "" {
		newErrorResponse(c, http.StatusUnauthorized, "empty auth header")
		return
	}

	headerParts := strings.Split(header, " ")
	if len(headerParts) != 2 {
		newErrorResponse(c, http.StatusUnauthorized, "invalid auth header")
		return
	}

	userID, username, err := jwtutil.ParseToken(headerParts[1])

	if err != nil {
		newErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}

	c.Set(constants.UserCtx, userID)
	c.Set(constants.UsernameCtx, username)

	c.Next()
}
