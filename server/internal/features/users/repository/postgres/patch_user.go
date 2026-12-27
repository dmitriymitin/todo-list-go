package users_postgres_repository

import (
	"context"
	"fmt"

	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
	"github.com/jackc/pgx/v5"
)

func (r *UsersRepository) PatchUser(ctx context.Context, userID int64, expectedRowVersion int64, user domain_user.UserPatch) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOptTimeout())
	defer cancel()

	query := `
	UPDATE todoapp.users
	SET full_name = CASE
			WHEN @full_name_present THEN @full_name
			ELSE full_name
		END,
		phone_number = CASE
			WHEN @phone_number_present THEN @phone_number
			ELSE phone_number
		END,
	    row_version = row_version+1
	WHERE id = @id AND row_version = @row_version;
	`

	cmdTag, err := r.pool.Exec(ctx, query, pgx.StrictNamedArgs{
		"id":                   userID,
		"row_version":          expectedRowVersion,
		"full_name_present":    user.FullName.Present,
		"full_name":            user.FullName.Value,
		"phone_number_present": user.PhoneNumber.Present,
		"phone_number":         user.PhoneNumber.Value,
	})
	if err != nil {
		return fmt.Errorf("exec query: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("user with id='%d' concurrently accessed: %w", userID, core_errors.ErrConflict)
	}

	return nil
}
