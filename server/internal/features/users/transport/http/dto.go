package users_transport_http

import domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"

type userDtoCommonResponse struct {
	ID          int64   `json:"id"`
	FullName    string  `json:"fullName"`
	PhoneNumber *string `json:"phoneNumber"`
}

func getUserDTOCommonFromDomain(user domain_user.User) userDtoCommonResponse {
	return userDtoCommonResponse{
		ID:          user.ID,
		FullName:    user.FullName,
		PhoneNumber: user.PhoneNumber,
	}
}
