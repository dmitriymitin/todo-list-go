package users_service

import (
	"context"
	"fmt"

	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
)

func (s *UsersService) PatchUser(ctx context.Context, userID int64, expectedRowVersion int64, user domain_user.UserPatch) error {
	if err := user.Validate(); err != nil {
		return fmt.Errorf("patch user validate: %w", err)
	}

	if err := s.usersRepository.PatchUser(ctx, userID, expectedRowVersion, user); err != nil {
		return fmt.Errorf("patch user by repository: %w", err)
	}

	return nil
}
