package core_http_response

import (
	"errors"
	"net/http"

	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	"go.uber.org/zap"
)

type errorResponse struct {
	Message string `json:"message"`
}

func getErrorPropertiesByError(err error, log *core_logger.Logger) (statusCode int, logFunc func(string, ...zap.Field)) {
	switch {
	case errors.Is(err, core_errors.ErrNotFound):
		statusCode = http.StatusNotFound
		logFunc = log.Debug

	case errors.Is(err, core_errors.ErrInvalidArgument):
		statusCode = http.StatusBadRequest
		logFunc = log.Warn

	case errors.Is(err, core_errors.ErrConflict):
		statusCode = http.StatusConflict
		logFunc = log.Warn

	default:
		statusCode = http.StatusInternalServerError
		logFunc = log.Error
	}

	return statusCode, logFunc
}
