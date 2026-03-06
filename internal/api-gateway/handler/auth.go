package handler

import (
	"log"
	"net/http"
	"time"

	_ "github.com/KontoraI/mint-back/docs"
	"github.com/KontoraI/mint-back/pkg/models"
	authpb "github.com/KontoraI/mint-back/pkg/proto/auth"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// signUp godoc
//
//	@Summary		Register user
//	@Description	Register new user
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			input	body		SignUpInput	true	"Credentials for registration"
//	@Success		200		{object}	AuthResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/auth/sign-up [post]
func (h *Handler) signUp(c *gin.Context) {
	var input SignUpInput

	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	_, err := h.services.Auth.SignUp(c.Request.Context(), &authpb.SignUpRequest{
		Username:     input.Username,
		PasswordHash: input.PasswordHash,
		ClientSalt:   input.ClientSalt,
		ServerSalt:   input.ServerSalt,
		EncryptedKey: input.EncryptedKey,
		PublicKey:    input.PublicKey,
	})

	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.JSON(http.StatusCreated, MessageResponse{
		Message: "User registered successfully",
	})
}

// getUserSalt godoc
//
//	@Summary		get user salt
//	@Description	Get user salt for registration
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Success		200		{object}	GetUserSaltResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/auth/user/:username/salt [post]
func (h *Handler) getUserSalt(c *gin.Context) {

	username, ok := c.Params.Get("username")
	if !ok {
		newErrorResponse(c, http.StatusBadRequest, "invalid parameter")
		return
	}

	resp, err := h.services.Auth.GetUserSalt(c.Request.Context(), &authpb.GetUserSaltRequest{
		Username: username,
	})
	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.JSON(http.StatusOK, GetUserSaltResponse{
		ServerSalt: resp.ServerSalt,
		ClientSalt: resp.ClientSalt,
	})
}

// signIn godoc
//
//	@Summary		Login user
//	@Description	Authenticate user and get tokens
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			input	body		SignInInput	true	"Credentials for login"
//	@Success		200		{object}	AuthResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/auth/sign-in [post]
func (h *Handler) signIn(c *gin.Context) {

	var input SignInInput

	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := h.services.Auth.SignIn(c.Request.Context(), &authpb.SignInRequest{
		Username:     input.Username,
		PasswordHash: input.Password,
	})

	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.SetCookie("refresh_token", resp.RefreshToken, getMaxAge(resp.ExpiresAtRefresh), "/auth", "", true, true)

	c.JSON(http.StatusOK, AuthResponse{
		AccessToken:  resp.AccessToken,
		EncryptedKey: resp.EncryptedKey,
		PublicKey:    resp.PublicKey,
		User:         *models.MapProtoToUser(resp.User),
	})
}

// refreshToken godoc
//
//	@Summary		Refresh token
//	@Description	get new tokens by refreshToken
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			input	body		RefreshTokenInput	true	"Credentials for refresh"
//	@Success		200		{object}	RefreshResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/auth/refresh [post]
func (h *Handler) refreshToken(c *gin.Context) {

	var RefreshTokenInput RefreshTokenInput

	if err := c.BindJSON(&RefreshTokenInput); err != nil {
		newErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		newErrorResponse(c, http.StatusUnauthorized, "refresh token not found")
		return
	}

	resp, err := h.services.Auth.RefreshToken(c.Request.Context(), &authpb.RefreshTokenRequest{
		RefreshToken: refreshToken,
		DeviceId:     RefreshTokenInput.DeviceID,
	})

	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.SetCookie("refresh_token", resp.RefreshToken, getMaxAge(resp.ExpiresAtRefresh), "/auth", "", true, true)

	c.JSON(http.StatusOK, RefreshResponse{
		AccessToken: resp.AccessToken,
	})
}

func parseGRPCError(c *gin.Context, err error) {
	st, ok := status.FromError(err)
	if !ok {
		newErrorResponse(c, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if st.Code() == codes.Internal || st.Code() == codes.Unknown {
		log.Printf("GRPC Internal Error: %v", err)
	}

	var httpCode int
	switch st.Code() {
	case codes.InvalidArgument:
		httpCode = http.StatusBadRequest
	case codes.Unauthenticated:
		httpCode = http.StatusUnauthorized
	case codes.PermissionDenied:
		httpCode = http.StatusForbidden
	case codes.NotFound:
		httpCode = http.StatusNotFound
	case codes.AlreadyExists:
		httpCode = http.StatusConflict
	case codes.Unavailable:
		httpCode = http.StatusServiceUnavailable
	default:
		httpCode = http.StatusInternalServerError
	}

	newErrorResponse(c, httpCode, st.Message())
}

func getMaxAge(expiresAtRefresh int64) int {
	return int(expiresAtRefresh - time.Now().Unix())
}
