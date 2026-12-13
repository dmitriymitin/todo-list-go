package core_http_middleware

import (
	"net/http"

	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_transport_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
)

func Panic() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			l := core_logger.FromContext(r.Context())

			responseHandler := core_transport_http_response.NewHTTPResponseHandler(l, w)

			defer func() {
				if p := recover(); p != nil {
					responseHandler.PanicResponse(p, "during handle HTTP request got unexpected panic")
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
