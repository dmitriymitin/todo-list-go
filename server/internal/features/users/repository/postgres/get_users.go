package users_postgres_repository

import (
	"context"
	"fmt"

	"github.com/dmitriymitin/todo-list-go/internal/core/domain"
	"github.com/jackc/pgx/v5"
)

func (r *UsersRepository) GetUsers(ctx context.Context, limit *uint, offset *uint) ([]domain.User, int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOptTimeout())
	defer cancel()

	countQuery := `
	SELECT count(*) as total_count
	FROM todoapp.users
	`

	var totalCount int
	if err := r.pool.QueryRow(ctx, countQuery).Scan(&totalCount); err != nil {
		return nil, 0, fmt.Errorf("get users count scan: %w", err)
	}

	query := `
    SELECT id, row_version, full_name, phone_number
    FROM todoapp.users
    ORDER BY id
    LIMIT $1
    OFFSET $2
    `

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("get users query: %w", err)
	}

	models, err := pgx.CollectRows(rows, pgx.RowToStructByName[userModel])
	if err != nil {
		return nil, 0, fmt.Errorf("collect users: %w", err)
	}

	users := make([]domain.User, 0, len(models))

	for _, model := range models {
		users = append(users, model.toDomain())
	}

	return users, totalCount, nil
}
