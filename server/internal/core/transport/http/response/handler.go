package core_transport_http_response

import (
	"encoding/json"
	"fmt"
	"net/http"

	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	"go.uber.org/zap"
)

type HTTPResponseHandler struct {
	log *core_logger.Logger
	w   http.ResponseWriter
}

func NewHTTPResponseHandler(log *core_logger.Logger, w http.ResponseWriter) *HTTPResponseHandler {
	return &HTTPResponseHandler{
		log: log,
		w:   w,
	}
}

func (h *HTTPResponseHandler) ErrorResponse(
	statusCode int,
	code ErrorCode,
	message string,
) {
	h.w.Header().Set("Content-Type", "application/json")
	h.w.WriteHeader(statusCode)

	response := ErrorResponse{
		Code:    code,
		Message: message,
	}

	if err := json.NewEncoder(h.w).Encode(response); err != nil {
		h.log.Error("write HTTP response failed", zap.Error(err))
	}
}

func (h *HTTPResponseHandler) PanicResponse(p any, msg string) {
	err := fmt.Errorf("unexpected panic: %v", p)

	h.log.Error(msg, zap.Error(err))

	h.ErrorResponse(
		http.StatusInternalServerError,
		ErrorCodeInternalServerError,
		"Internal server error",
	)
}
