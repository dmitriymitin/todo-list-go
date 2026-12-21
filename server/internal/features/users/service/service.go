package users_service

import (
	"context"

	"github.com/dmitriymitin/todo-list-go/internal/core/domain"
)

type UsersService struct {
	usersRepository UsersRepository
}

type UsersRepository interface {
	CreateUser(ctx context.Context, user domain.User) (int64, error)
	GetUsers(ctx context.Context, limit uint, offset uint) ([]domain.User, int, error)
	GetUser(ctx context.Context, userID int64) (domain.User, error)
	DeleteUser(ctx context.Context, userID int64) error
}

func New(usersRepository UsersRepository) *UsersService {
	return &UsersService{
		usersRepository: usersRepository,
	}
}
