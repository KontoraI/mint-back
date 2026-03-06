package handler

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	_ "github.com/foruww/mint-back/docs"
	"github.com/foruww/mint-back/pkg/constants"
	userpb "github.com/foruww/mint-back/pkg/proto/user"
	"github.com/gin-gonic/gin"
)

const (
	bucket   = "6f3f025c-9e19d0dc-1aeb-4e36-85f6-ef9b037ef63b"
	endpoint = "https://s3.timeweb.cloud"
)

// GetAvatarUploadURL godoc
//
//	@Summary		Get upload-url for avatar
//	@Description	Get presigned url to upload avatar to s3
//	@Tags			avatar
//	@Produce		json
//	@Success		200	{object}	GetAvatarUploadURLResponse
//	@Failure		400	{object}	ErrorResponse
//	@Failure		401	{object}	ErrorResponse
//	@Failure		500	{object}	ErrorResponse
//	@Security		ApiKeyAuth
//	@Router			/avatar/upload-url [get]
func (h *Handler) getAvatarUploadURL(c *gin.Context) {

	userID := c.MustGet(constants.UserCtx).(int)
	objectKey := fmt.Sprintf("avatars/%d_%d.jpg", userID, time.Now().Unix())

	presignClient := s3.NewPresignClient(h.s3Client)
	presignedRequest, err := presignClient.PresignPutObject(c.Request.Context(), &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(objectKey),
		ACL:    "public-read",
	})

	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, "failed to generate upload url")
		return
	}

	c.JSON(200, GetAvatarUploadURLResponse{
		UploadURL: presignedRequest.URL,
		Key:       objectKey,
	})

}

// ConfirmUploadAvatar godoc
//
//	@Summary		Confirm upload avatar
//	@Description	Confirm uploaded avatar and set it to user profile
//	@Tags			avatar
//	@Accept			json
//	@Produce		json
//	@Param			input	body	ConfirmAvatarURLInput	true	"Credentials for confirm avatar"
//	@Success		200		{object}	ConfirmAvatarURLResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		ApiKeyAuth
//	@Router			/avatar/confirm [post]
func (h *Handler) confirmAvatar(c *gin.Context) {

	var input ConfirmAvatarURLInput

	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid input")
		return
	}

	userID := c.MustGet(constants.UserCtx).(int)

	expectedPrefix := fmt.Sprintf("avatars/%d_", userID)
	if !strings.HasPrefix(input.Key, expectedPrefix) {
		newErrorResponse(c, http.StatusForbidden, "not your avatar, buddy")
		return
	}

	_, err := h.services.User.UpdateAvatar(getMD(c), &userpb.UpdateAvatarRequest{
		Key: input.Key,
	})
	if err != nil {
		parseGRPCError(c, err)
		return
	}

	c.JSON(200, ConfirmAvatarURLResponse{
		AvatarURL: fmt.Sprintf("%s/%s/%s", endpoint, bucket, input.Key),
		Message:   "avatar updated",
	})
}

// DeleteAvatar godoc
//
//	@Summary		Delete avatar
//	@Description	Delete avatar from user profile
//	@Tags			avatar
//	@Produce		json
//	@Success		200		{object}	MessageResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Security		ApiKeyAuth
//	@Router			/avatar [delete]
func (h *Handler) deleteAvatar(c *gin.Context) {

	resp, err := h.services.User.DeleteAvatar(getMD(c), &userpb.DeleteAvatarRequest{})
	if err != nil {
		parseGRPCError(c, err)
		return
	}

	_, err = h.s3Client.DeleteObject(c, &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(resp.OldKey),
	})

	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(200, MessageResponse{
		Message: "avatar was deleted",
	})
}
