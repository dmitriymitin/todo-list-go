package users_transport_http

import (
	"context"

	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
	core_http_server "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/server"
)

type UsersHTTPHandler struct {
	usersService UsersService
}

type UsersService interface {
	CreateUser(ctx context.Context, user domain_user.UserCreateInput) (int64, error)
	GetUsers(ctx context.Context, limit *uint, offset *uint) ([]domain_user.User, int, error)
	GetUser(ctx context.Context, userID int64) (domain_user.User, error)
	DeleteUser(ctx context.Context, userID int64) error
	PatchUser(ctx context.Context, userID int64, expectedRowVersion int64, user domain_user.UserPatch) error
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
			Pattern: "GET /users/{id}",
			Handler: h.GetUser,
		},
		{
			Pattern: "DELETE /users/{id}",
			Handler: h.DeleteUser,
		},
		{
			Pattern: "PATCH /users/{id}",
			Handler: h.PatchUser,
		},
	}
}
