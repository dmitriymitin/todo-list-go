package core_requestid

import (
	"context"
	"fmt"
)

type contextKey struct{}

func WithContext(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, contextKey{}, requestID)
}

func FromContext(ctx context.Context) string {
	requestID, ok := ctx.Value(contextKey{}).(string)
	if !ok {
		fmt.Println("no request id in context")
	}

	return requestID
}
