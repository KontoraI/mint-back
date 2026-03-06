package kafka

import "time"

const (
	maxRetries = 10
	retryDelay = 2 * time.Second
)
