package users_service

import (
	"context"

	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
)

type UsersService struct {
	usersRepository UsersRepository
}

type UsersRepository interface {
	CreateUser(ctx context.Context, user domain_user.UserCreateInput) (int64, error)
	GetUsers(ctx context.Context, limit uint, offset uint) ([]domain_user.User, int, error)
	GetUser(ctx context.Context, userID int64) (domain_user.User, error)
	DeleteUser(ctx context.Context, userID int64) error
	PatchUser(ctx context.Context, userID int64, expectedRowVersion int64, user domain_user.UserPatch) error
}

func New(usersRepository UsersRepository) *UsersService {
	return &UsersService{
		usersRepository: usersRepository,
	}
}
