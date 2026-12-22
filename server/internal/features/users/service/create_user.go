package users_service

import (
	"context"
	"fmt"

	"github.com/dmitriymitin/todo-list-go/internal/core/domain"
	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
)

func (s *UsersService) CreateUser(ctx context.Context, user domain_user.UserCreateInput) (int64, error) {
	if err := user.Validate(); err != nil {
		return domain.UnsetID, fmt.Errorf("create user validate: %w", err)
	}

	userId, err := s.usersRepository.CreateUser(ctx, user)
	if err != nil {
		return domain.UnsetID, fmt.Errorf("create user by repository: %w", err)
	}

	return userId, nil
}
