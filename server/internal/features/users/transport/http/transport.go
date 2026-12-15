package users_transport_http

import (
	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_server "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/server"
)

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

func (h *UsersHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Pattern: "POST /users",
			Handler: h.CreateUser,
		},
	}
}
