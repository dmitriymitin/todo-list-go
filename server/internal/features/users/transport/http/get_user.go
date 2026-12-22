package users_transport_http

import (
	"fmt"
	"net/http"
	"strconv"

	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
)

type GetUserResponse struct {
	ID          int64   `json:"id"`
	RowVersion  int64   `json:"rowVersion"`
	FullName    string  `json:"fullName"`
	PhoneNumber *string `json:"phoneNumber"`
}

func (h *UsersHTTPHandler) GetUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHandler(log, rw)

	log.Debug("invoke GetUser handler")

	userIDParam := r.PathValue("id")
	userID, err := strconv.Atoi(userIDParam)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("parse user id: %v %w", err, core_errors.ErrInvalidArgument), "invalid user id")
		return
	}

	user, err := h.usersService.GetUser(ctx, int64(userID))
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get user")
		return
	}

	dto := getUserDTOFromDomain(user)
	responseHandler.JsonResponse(dto, http.StatusOK)
}

func getUserDTOFromDomain(user domain_user.User) *GetUserResponse {
	return &GetUserResponse{
		ID:          user.ID,
		RowVersion:  user.RowVersion,
		FullName:    user.FullName,
		PhoneNumber: user.PhoneNumber,
	}
}
