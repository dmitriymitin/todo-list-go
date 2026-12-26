package users_transport_http

import (
	"fmt"
	"net/http"
	"strconv"

	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_request "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/request"
	core_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
	core_http_types "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/types"
)

type PatchUserQueryParams struct {
	RowVersion int64 `form:"rowVersion" validate:"required"`
}

type PatchUserRequest struct {
	FullName    core_http_types.Optional[string] `json:"fullName"`
	PhoneNumber core_http_types.Optional[string] `json:"phoneNumber"`
}

func (h *UsersHTTPHandler) PatchUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHandler(log, rw)

	log.Debug("invoke PatchUser handler")

	userIDParam := r.PathValue("id")
	userID, err := strconv.Atoi(userIDParam)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("parse user id: %v %w", err, core_errors.ErrInvalidArgument), "invalid user id")
		return
	}

	var queryParams PatchUserQueryParams
	if err := core_http_request.DecodeAndValidateQueryParams(r, &queryParams); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate patch user query params")
		return
	}

	var request PatchUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate patch user request")
		return
	}

	userPatch := domainFromPatchUserDTO(request)
	if err := h.usersService.PatchUser(ctx, int64(userID), queryParams.RowVersion, userPatch); err != nil {
		responseHandler.ErrorResponse(err, fmt.Sprintf("failed to patch user"))
		return
	}

	responseHandler.NoContentResponse()
}

func domainFromPatchUserDTO(dto PatchUserRequest) domain_user.UserPatch {
	return domain_user.UserPatch{
		FullName:    dto.FullName.ToDomain(),
		PhoneNumber: dto.PhoneNumber.ToDomain(),
	}
}
