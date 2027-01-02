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
	CreateUser(ctx context.Context, user domain_user.UserCreate) (int64, error)
	GetUsers(ctx context.Context, limit *int64, offset *int64) ([]domain_user.User, int, error)
	GetUser(ctx context.Context, userId int64) (domain_user.User, error)
	DeleteUser(ctx context.Context, userId int64) error
	PatchUser(ctx context.Context, userId int64, expectedRowVersion int64, user domain_user.UserPatch) error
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
			Handler: h.createUser,
		},
		{
			Pattern: "GET /users",
			Handler: h.getUsers,
		},
		{
			Pattern: "GET /users/{id}",
			Handler: h.getUser,
		},
		{
			Pattern: "DELETE /users/{id}",
			Handler: h.deleteUser,
		},
		{
			Pattern: "PATCH /users/{id}",
			Handler: h.patchUser,
		},
	}
}
