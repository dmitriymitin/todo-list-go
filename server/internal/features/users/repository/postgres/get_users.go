package users_postgres_repository

import (
	"context"
	"fmt"

	"github.com/dmitriymitin/todo-list-go/internal/core/domain"
	"github.com/jackc/pgx/v5"
)

const unsetTotalCount = -1

type getUsersModel struct {
	userModel
	TotalCount int `db:"total_count"`
}

func (r *UsersRepository) GetUsers(ctx context.Context, limit *uint, offset *uint) ([]domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOptTimeout())
	defer cancel()

	query := `
    SELECT 
        id, 
        row_version, 
        full_name, 
        phone_number,
        COUNT(*) OVER() AS total_count
    FROM todoapp.users
    LIMIT $1
    OFFSET $2
    `

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get users query: %w", err)
	}

	models, err := pgx.CollectRows(
		rows,
		pgx.RowToStructByName[getUsersModel],
	)
	if err != nil {
		return nil, fmt.Errorf("collect users: %w", err)
	}

	users := make([]domain.User, 0, len(models))
	var totalCount = unsetTotalCount

	for _, model := range models {
		if totalCount == unsetTotalCount {
			totalCount = model.TotalCount
		}

		users = append(users, model.toDomain())
	}

	return users, nil
}
