package core_http_middleware

import (
	"net/http"
	"time"

	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
	"go.uber.org/zap"
)

func Trace() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log := core_logger.FromContext(r.Context())
			rw := core_http_response.NewResponseWriter(w)

			before := time.Now()
			log.Debug(
				">>> incoming HTTP request",
				zap.Time("time", before.UTC()),
				zap.String("method", r.Method), zap.String("url", r.URL.String()),
			)

			next.ServeHTTP(rw, r)

			latency := zap.Duration("latency", time.Now().Sub(before))
			log.Debug(
				"<<< done HTTP request",
				latency,
				zap.Int("statusCode", rw.GetStatusCodeOrPanic()),
				zap.String("method", r.Method), zap.String("url", r.URL.String()),
			)
		})
	}
}
