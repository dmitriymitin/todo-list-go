package users_service

import (
	"context"
	"fmt"

	"github.com/dmitriymitin/todo-list-go/internal/core/domain"
)

func (s *UsersService) GetUser(ctx context.Context, userID int64) (domain.User, error) {
	user, err := s.usersRepository.GetUser(ctx, userID)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user repository: %w", err)
	}

	return user, err
}
