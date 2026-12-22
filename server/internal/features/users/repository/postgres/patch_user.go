package users_postgres_repository

import (
	"context"
	"fmt"

	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
)

func (r *UsersRepository) PatchUser(ctx context.Context, userID int64, user domain_user.UserPatch) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOptTimeout())
	defer cancel()

	query := `
	UPDATE todoapp.users 
	SET full_name = CASE WHEN $2 THEN $3 ELSE full_name END,
	    phone_number = CASE WHEN $4 THEN $5 ELSE phone_number END
	WHERE id = $1
	`

	cmdTag, err := r.pool.Exec(
		ctx, query,
		userID,
		user.FullName.Present, user.FullName.Value,
		user.PhoneNumber.Present, user.PhoneNumber.Value,
	)
	if err != nil {
		return fmt.Errorf("exec query: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("user with id='%d': %w", userID, core_errors.ErrNotFound)
	}

	return nil
}
