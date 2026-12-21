package users_transport_http

import (
	"net/http"

	"github.com/dmitriymitin/todo-list-go/internal/core/domain"
	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_request "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/request"
	core_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
)

type GetUsersQueryParams struct {
	Limit  *uint `form:"limit"  validate:"omitempty,min=1,max=100"`
	Offset *uint `form:"offset" validate:"omitempty"`
}

type GetUserResponseItem struct {
	ID          int64   `json:"id"`
	RowVersion  int64   `json:"rowVersion"`
	FullName    string  `json:"fullName"`
	PhoneNumber *string `json:"phoneNumber"`
}

func (h *UsersHTTPHandler) GetUsers(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHandler(log, rw)

	log.Debug("invoke GetUsers handler")

	var queryParams GetUsersQueryParams
	if err := core_http_request.DecodeAndValidateQueryParams(r, &queryParams); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate get users query params")
		return
	}

	users, totalCount, err := h.usersService.GetUsers(ctx, queryParams.Limit, queryParams.Offset)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get users")
		return
	}

	response := core_http_response.PaginatedResponse[GetUserResponseItem]{
		Items:      getUsersDTOFromDomain(users),
		TotalCount: totalCount,
	}
	responseHandler.JsonResponse(response, http.StatusOK)
}

func getUsersItemDTOFromDomain(user domain.User) GetUserResponseItem {
	return GetUserResponseItem{
		ID:          user.ID,
		RowVersion:  user.RowVersion,
		FullName:    user.FullName,
		PhoneNumber: user.PhoneNumber,
	}
}

func getUsersDTOFromDomain(users []domain.User) []GetUserResponseItem {
	result := make([]GetUserResponseItem, 0, len(users))

	for _, user := range users {
		result = append(result, getUsersItemDTOFromDomain(user))
	}

	return result
}
