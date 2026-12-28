package users_service

import (
	"context"
	"fmt"
	"math"

	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
)

const MaxUsersLimit uint = 100
const DefaultUsersOffset uint = 0

func (s *UsersService) GetUsers(ctx context.Context, limitArg *uint, offsetArg *uint) ([]domain_user.User, int, error) {
	limit := MaxUsersLimit
	offset := DefaultUsersOffset

	if limitArg != nil {
		limit = *limitArg
	}

	if offsetArg != nil {
		offset = *offsetArg
	}

	if limit == 0 || limit > MaxUsersLimit {
		err := fmt.Errorf("invalid limit %d: %w", limit, core_errors.ErrInvalidArgument)
		return nil, 0, err
	}

	if uint64(offset) > math.MaxInt64 {
		err := fmt.Errorf("invalid offset %d: %w", offset, core_errors.ErrInvalidArgument)
		return nil, 0, err
	}

	users, totalCount, err := s.usersRepository.GetUsers(ctx, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("get users by repository: %w", err)
	}

	return users, totalCount, nil
}
