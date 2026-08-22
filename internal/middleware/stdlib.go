package middleware

import (
	"context"
	"time"
)

func contextWith(parent context.Context, key contextKey, value any) context.Context {
	return context.WithValue(parent, key, value)
}

func contextWithTimeout(parent context.Context, duration time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, duration)
}
