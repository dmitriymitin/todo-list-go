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
			method := zap.String("method", r.Method)
			log.Debug(
				">>> incoming HTTP request",
				zap.Time("time", before.UTC()),
				method, zap.String("url", r.URL.String()),
			)

			next.ServeHTTP(rw, r)

			log.Debug(
				"<<< done HTTP request",
				zap.Int("statusCode", rw.GetStatusCodeOrPanic()),
				zap.Duration("latency", time.Now().Sub(before)),
				method, zap.String("url", r.URL.String()),
			)
		})
	}
}
