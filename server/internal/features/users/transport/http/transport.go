package users_transport_http

import core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"

type UsersHTTPHandler struct {
	logger *core_logger.Logger

	usersService UsersService
}

type UsersService interface{}

func NewUsersHTTPHandler(usersService UsersService) *UsersHTTPHandler {
	return &UsersHTTPHandler{
		usersService: usersService,
	}
}
