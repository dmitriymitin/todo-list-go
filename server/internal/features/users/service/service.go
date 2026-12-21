package users_service

import (
	"context"

	"github.com/dmitriymitin/todo-list-go/internal/core/domain"
)

type UserService struct {
	usersRepository UsersRepository
}

type UsersRepository interface {
	CreateUser(ctx context.Context, user domain.User) (int64, error)
	GetUsers(ctx context.Context, limit *uint, offset *uint) ([]domain.User, int, error)
}

func New(usersRepository UsersRepository) *UserService {
	return &UserService{
		usersRepository: usersRepository,
	}
}
