package users_transport_http

import domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"

type userDtoCommonResponse struct {
	ID          int64   `json:"id"`
	RowVersion  int64   `json:"rowVersion"`
	FullName    string  `json:"fullName"`
	PhoneNumber *string `json:"phoneNumber"`
}

func getUserDTOCommonFromDomain(user domain_user.User) userDtoCommonResponse {
	return userDtoCommonResponse{
		ID:          user.ID,
		RowVersion:  user.RowVersion,
		FullName:    user.FullName,
		PhoneNumber: user.PhoneNumber,
	}
}
