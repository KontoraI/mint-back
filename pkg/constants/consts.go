package constants

const AuthorizationHeader = "Authorization"

type ctxKey int

const (
	UserCtx ctxKey = iota
	UsernameCtx
)
