package users_transport_http

import (
	"fmt"
	"net/http"

	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_request "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/request"
	core_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
)

func (h *UsersHTTPHandler) deleteUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHandler(log, rw)

	log.Debug("invoke DeleteUser handler")

	userId, err := core_http_request.ParsePathID(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "invalid user id")
		return
	}

	if err := h.usersService.DeleteUser(ctx, userId); err != nil {
		responseHandler.ErrorResponse(err, fmt.Sprintf("failed delete user %d", userId))
		return
	}

	responseHandler.NoContentResponse()
}
