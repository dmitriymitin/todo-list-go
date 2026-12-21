package users_service

import (
	"context"
	"fmt"

	"github.com/dmitriymitin/todo-list-go/internal/core/domain"
)

func (u *UserService) GetUsers(ctx context.Context, limit *uint, offset *uint) ([]domain.User, int, error) {
	users, totalCount, err := u.usersRepository.GetUsers(ctx, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("get users by repository: %w", err)
	}

	return users, totalCount, nil
}
