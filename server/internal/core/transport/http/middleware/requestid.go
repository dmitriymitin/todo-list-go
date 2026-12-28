package core_http_middleware

import (
	"net/http"

	"github.com/google/uuid"

	core_requestid "github.com/dmitriymitin/todo-list-go/internal/core/requestid"
)

func RequestID() Middleware {
	const requestIDHeader = "X-Request-ID"
	
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get(requestIDHeader)

			if _, err := uuid.Parse(requestID); err != nil {
				requestID = uuid.NewString()
			}

			w.Header().Set(requestIDHeader, requestID)

			ctx := core_requestid.WithContext(r.Context(), requestID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
