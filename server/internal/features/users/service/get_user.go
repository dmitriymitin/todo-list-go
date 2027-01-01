package users_service

import (
	"context"
	"fmt"

	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
)

func (s *UsersService) GetUser(ctx context.Context, userID int64) (domain_user.User, error) {
	user, err := s.usersRepository.GetUser(ctx, userID)
	if err != nil {
		return domain_user.User{}, fmt.Errorf("get user by repository: %w", err)
	}

	return user, nil
}
