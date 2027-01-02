package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
	core_postgres_pool "github.com/dmitriymitin/todo-list-go/internal/core/repository/postgres/pool"
)

func (r *UsersRepository) DeleteUser(ctx context.Context, userID int64) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOptTimeout())
	defer cancel()

	query := `
	DELETE FROM todoapp.users
	WHERE id = $1;
	`

	cmdTag, err := r.pool.Exec(ctx, query, userID)
	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrRestrictViolation) {
			return fmt.Errorf(
				"cannot delete user %d because they are referenced by other records: %w",
				userID,
				core_errors.ErrConflict,
			)
		}

		return fmt.Errorf("exec query: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf(
			"user with id='%d': %w",
			userID,
			core_errors.ErrNotFound,
		)
	}

	return nil
}
