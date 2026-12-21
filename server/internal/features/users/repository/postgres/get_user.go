package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/dmitriymitin/todo-list-go/internal/core/domain"
	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
	"github.com/jackc/pgx/v5"
)

func (r *UsersRepository) GetUser(ctx context.Context, userID int64) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOptTimeout())
	defer cancel()

	query := `
	SELECT id, row_version, full_name, phone_number 
	FROM todoapp.users 
	WHERE id=$1;
    `

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return domain.User{}, fmt.Errorf("get users query: %w", err)
	}

	model, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[userModel])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, fmt.Errorf("user with id %d not found: %w", userID, core_errors.ErrNotFound)
		}

		return domain.User{}, fmt.Errorf("collect user: %w", err)
	}

	return model.toDomain(), nil
}
