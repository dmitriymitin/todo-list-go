package core_logger

import "context"

type contextKey struct{}

func WithContext(ctx context.Context, log *Logger) context.Context {
	return context.WithValue(ctx, contextKey{}, log)
}

func FromContext(ctx context.Context) *Logger {
	log, ok := ctx.Value(contextKey{}).(*Logger)
	if !ok {
		panic("no logger in context")
	}

	return log
}
