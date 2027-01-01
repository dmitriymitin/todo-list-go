package users_transport_http

import (
	"net/http"

	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_request "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/request"
	core_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
)

type getUsersQueryParams struct {
	Limit  *int64 `form:"limit"`
	Offset *int64 `form:"offset"`
}

type getUserResponseItem struct {
	ID          int64   `json:"id"`
	RowVersion  int64   `json:"rowVersion"`
	FullName    string  `json:"fullName"`
	PhoneNumber *string `json:"phoneNumber"`
}

func (h *UsersHTTPHandler) getUsers(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHandler(log, rw)

	log.Debug("invoke GetUsers handler")

	var queryParams getUsersQueryParams
	if err := core_http_request.DecodeAndValidateQueryParams(r, &queryParams); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate get users query params")
		return
	}

	domains, totalCount, err := h.usersService.GetUsers(ctx, queryParams.Limit, queryParams.Offset)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get users")
		return
	}

	response := core_http_response.PaginatedResponse[getUserResponseItem]{
		Items:      getUsersDTOFromDomains(domains),
		TotalCount: totalCount,
	}

	responseHandler.JsonResponse(response, http.StatusOK)
}

func getUsersDTOFromDomains(userDomains []domain_user.User) []getUserResponseItem {
	userDto := make([]getUserResponseItem, 0, len(userDomains))

	for _, user := range userDomains {
		userDto = append(userDto, getUserResponseItem{
			ID:          user.ID,
			RowVersion:  user.RowVersion,
			FullName:    user.FullName,
			PhoneNumber: user.PhoneNumber,
		})
	}

	return userDto
}
