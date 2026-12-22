package users_transport_http

import (
	"net/http"

	"github.com/dmitriymitin/todo-list-go/internal/core/domain"
	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_request "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/request"
	core_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
)

type CreateUserRequest struct {
	FullName    string  `json:"fullName"`
	PhoneNumber *string `json:"phoneNumber"`
}

type CreateUserResponse struct {
	ID int64 `json:"id"`
}

func (h *UsersHTTPHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHandler(log, rw)

	log.Debug("invoke CreateUser handler")

	var request CreateUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate create user request")
		return
	}

	userId, err := h.usersService.CreateUser(ctx, domainFromCreateUserDTO(request))
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create user")
		return
	}

	var response = CreateUserResponse{
		ID: userId,
	}
	responseHandler.JsonResponse(&response, http.StatusCreated)
}

func domainFromCreateUserDTO(dto CreateUserRequest) domain_user.User {
	return domain_user.User{
		ID:          domain.UnsetID,
		RowVersion:  domain.UnsetRowVersion,
		FullName:    dto.FullName,
		PhoneNumber: dto.PhoneNumber,
	}
}
