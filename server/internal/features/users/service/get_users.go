package users_service

import (
	"context"
	"fmt"

	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
	core_service_pagination "github.com/dmitriymitin/todo-list-go/internal/core/service"
)

const MaxUsersLimit int64 = 100
const DefaultUsersOffset int64 = 0

func (s *UsersService) GetUsers(
	ctx context.Context,
	limitArg *int64,
	offsetArg *int64,
) ([]domain_user.User, int, error) {
	limit, offset, err := core_service_pagination.NormalizeLimitOffset(
		limitArg,
		offsetArg,
		MaxUsersLimit,
		DefaultUsersOffset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("normalize limit offset: %w", err)
	}

	domains, totalCount, err := s.usersRepository.GetUsers(ctx, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("get users by repository: %w", err)
	}

	return domains, totalCount, nil
}
