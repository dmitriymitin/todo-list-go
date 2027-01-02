package users_transport_http

import (
	"net/http"

	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_request "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/request"
	core_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
)

type createUserRequest struct {
	FullName    string  `json:"fullName"`
	PhoneNumber *string `json:"phoneNumber"`
}

type createUserResponse struct {
	ID int64 `json:"id"`
}

func (h *UsersHTTPHandler) createUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHandler(log, rw)

	log.Debug("invoke CreateUser handler")

	var req createUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate create user request")
		return
	}

	userId, err := h.usersService.CreateUser(ctx, domainFromCreateUserDTO(req))
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create user")
		return
	}

	var response = createUserResponse{
		ID: userId,
	}
	responseHandler.JsonResponse(&response, http.StatusCreated)
}

func domainFromCreateUserDTO(dto createUserRequest) domain_user.UserCreate {
	return domain_user.UserCreate{
		FullName:    dto.FullName,
		PhoneNumber: dto.PhoneNumber,
	}
}
