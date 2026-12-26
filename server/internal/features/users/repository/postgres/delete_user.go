package users_postgres_repository

import (
	"context"
	"fmt"

	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
)

func (r *UsersRepository) DeleteUser(ctx context.Context, userID int64) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOptTimeout())
	defer cancel()

	query := `
	DELETE FROM todoapp.users
	WHERE id = $1
	`

	cmdTag, err := r.pool.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("exec query: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("user with id='%d': %w", userID, core_errors.ErrNotFound)
	}

	return nil
}
