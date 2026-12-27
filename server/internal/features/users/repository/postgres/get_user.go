package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
	core_postgres_pool "github.com/dmitriymitin/todo-list-go/internal/core/repository/postgres/pool"
	"github.com/jackc/pgx/v5"
)

func (r *UsersRepository) GetUser(ctx context.Context, userID int64) (domain_user.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOptTimeout())
	defer cancel()

	query := `
	SELECT id, row_version, full_name, phone_number 
	FROM todoapp.users 
	WHERE id=$1;
    `

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return domain_user.User{}, fmt.Errorf("get users query: %w", err)
	}

	model, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[userModel])
	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain_user.User{}, fmt.Errorf("user with id %d not found: %w", userID, core_errors.ErrNotFound)
		}

		return domain_user.User{}, fmt.Errorf("collect user: %w", err)
	}

	return model.toDomain(), nil
}
