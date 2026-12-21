package core_http_middleware

import (
	"net/http"

	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_requestid "github.com/dmitriymitin/todo-list-go/internal/core/requestid"
	"go.uber.org/zap"
)

func Logger(log *core_logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := core_requestid.FromContext(r.Context())

			l := log.With(
				zap.String("request_id", requestID),
				zap.String("method", r.Method),
				zap.String("url", r.URL.String()),
			)

			ctx := core_logger.WithContext(r.Context(), l)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
