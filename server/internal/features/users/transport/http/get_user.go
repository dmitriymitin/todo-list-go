package users_transport_http

import (
	"fmt"
	"net/http"
	"strconv"

	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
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

	userID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		responseHandler.ErrorResponse(
			fmt.Errorf("parse user id: %v %w", err, core_errors.ErrInvalidArgument),
			"invalid user id",
		)
		return
	}

	user, err := h.usersService.GetUser(ctx, int64(userID))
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
