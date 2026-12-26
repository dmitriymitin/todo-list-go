package core_http_response

import (
	"encoding/json"
	"fmt"
	"net/http"

	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	"go.uber.org/zap"
)

type HTTPResponseHandler struct {
	log *core_logger.Logger
	rw  http.ResponseWriter
}

func NewHandler(log *core_logger.Logger, rw http.ResponseWriter) *HTTPResponseHandler {
	return &HTTPResponseHandler{
		log: log,
		rw:  rw,
	}
}

func (h *HTTPResponseHandler) JsonResponse(responseBody any, statusCode int) {
	h.rw.Header().Set("Content-Type", "application/json")

	h.rw.WriteHeader(statusCode)

	if err := json.NewEncoder(h.rw).Encode(&responseBody); err != nil {
		h.log.Error("write HTTP response", zap.Error(err))
	}
}

func (h *HTTPResponseHandler) NoContentResponse() {
	h.rw.WriteHeader(http.StatusNoContent)
}

func (h *HTTPResponseHandler) ErrorResponse(err error, msg string) {
	statusCode, logFunc := getErrorPropertiesByError(err, h.log)
	logFunc(msg, zap.Error(err))

	h.JsonResponse(
		errorResponse{
			Message: msg,
		},
		statusCode,
	)
}

func (h *HTTPResponseHandler) PanicResponse(p any, msg string) {
	err := fmt.Errorf("unexpected panic: %v", p)

	h.log.Error(msg, zap.Error(err))

	h.ErrorResponse(
		core_errors.ErrCodeInternalServerError,
		"Internal server error",
	)
}
