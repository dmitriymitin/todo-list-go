package users_transport_http

import (
	"encoding/json"
	"net/http"
)

type CreateUserRequest struct {
	FullName    string  `json:"fullName"`
	PhoneNumber *string `json:"phoneNumber"`
}

type CreateUserResponse struct {
	ID int64 `json:"id"`
}

func (h *UsersHTTPHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
	var request CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {

	}
}
