package users_postgres_repository

import (
	"context"
	"fmt"

	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
	core_postgres_pool "github.com/dmitriymitin/todo-list-go/internal/core/repository/postgres/pool"
)

func (r *UsersRepository) GetUsers(ctx context.Context, limit int64, offset int64) ([]domain_user.User, int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOptTimeout())
	defer cancel()

	tx, err := r.pool.BeginTx(ctx, core_postgres_pool.TxOptions{
		IsoLevel:   core_postgres_pool.RepeatableRead,
		AccessMode: core_postgres_pool.ReadOnly,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("begin get users transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	queryCount := `
	SELECT count(*) as total_count
	FROM todoapp.users;
	`

	var totalCount int
	if err := tx.QueryRow(ctx, queryCount).Scan(&totalCount); err != nil {
		return nil, 0, fmt.Errorf("get users count: %w", err)
	}

	query := `
    SELECT id, row_version, full_name, phone_number
    FROM todoapp.users
    ORDER BY id
    LIMIT $1 OFFSET $2;
    `

	rows, err := tx.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("get users query: %w", err)
	}

	models, err := core_postgres_pool.CollectRows(
		rows,
		core_postgres_pool.RowToStructByName[userModel],
	)
	if err != nil {
		return nil, 0, fmt.Errorf("collect users: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, 0, fmt.Errorf("get users transactions commit: %w", err)
	}

	domains := make([]domain_user.User, 0, len(models))
	for _, model := range models {
		domains = append(domains, model.toDomain())
	}

	return domains, totalCount, nil
}
