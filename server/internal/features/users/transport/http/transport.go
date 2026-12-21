package users_transport_http

import (
	"context"

	"github.com/dmitriymitin/todo-list-go/internal/core/domain"
	core_http_server "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/server"
)

type UsersHTTPHandler struct {
	usersService UsersService
}

type UsersService interface {
	CreateUser(ctx context.Context, user domain.User) (int64, error)
	GetUsers(ctx context.Context, limit *uint, offset *uint) ([]domain.User, int, error)
	GetUser(ctx context.Context, userID int64) (domain.User, error)
}

func NewHandler(usersService UsersService) *UsersHTTPHandler {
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
		{
			Pattern: "GET /users",
			Handler: h.GetUsers,
		},
		{
			Pattern: "GET /user/{userId}",
			Handler: h.GetUser,
		},
	}
}
