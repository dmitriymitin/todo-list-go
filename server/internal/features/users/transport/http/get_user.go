package users_transport_http

import (
	"net/http"

	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_request "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/request"
	core_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
)

type getUserResponse struct {
	userDtoCommonResponse
	RowVersion int64 `json:"rowVersion"`
}

func (h *UsersHTTPHandler) getUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHandler(log, rw)

	log.Debug("invoke GetUser handler")

	userId, err := core_http_request.ParsePathID(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "invalid user id")
		return
	}

	user, err := h.usersService.GetUser(ctx, userId)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get user")
		return
	}

	dto := getUserResponse{
		userDtoCommonResponse: getUserDTOCommonFromDomain(user),
		RowVersion:            user.RowVersion,
	}
	responseHandler.JsonResponse(dto, http.StatusOK)
}
