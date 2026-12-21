package users_transport_http

import (
	"fmt"
	"net/http"
	"strconv"

	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
)

func (h *UsersHTTPHandler) DeleteUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHandler(log, rw)

	log.Debug("invoke DeleteUser handler")

	userIDParam := r.PathValue("id")
	userID, err := strconv.Atoi(userIDParam)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("parse user id: %v %w", err, core_errors.ErrInvalidArgument), "invalid user id")
		return
	}

	if err := h.usersService.DeleteUser(ctx, int64(userID)); err != nil {
		responseHandler.ErrorResponse(err, fmt.Sprintf("failed delete user %d", userID))
		return
	}

	rw.WriteHeader(http.StatusNoContent)
}
