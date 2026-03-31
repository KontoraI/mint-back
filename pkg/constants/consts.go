package constants

const (
	AuthorizationHeader = "Authorization"

	S3Bucket   = "6f3f025c-9e19d0dc-1aeb-4e36-85f6-ef9b037ef63b"
	S3Endpoint = "https://s3.timeweb.cloud"
	ChatID     = "chat_id"
)

type ctxKey int

const (
	UserCtx ctxKey = iota
	UsernameCtx
)
