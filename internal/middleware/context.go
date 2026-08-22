package middleware

import (
	"context"

	"github.com/wyw14/cry-077/internal/domain"
)

type contextKey string

const (
	requestIDKey contextKey = "request_id"
	actorKey     contextKey = "actor"
)

func RequestID(ctx context.Context) string {
	value, _ := ctx.Value(requestIDKey).(string)
	return value
}

func Actor(ctx context.Context) (domain.Actor, bool) {
	value, ok := ctx.Value(actorKey).(domain.Actor)
	return value, ok
}
