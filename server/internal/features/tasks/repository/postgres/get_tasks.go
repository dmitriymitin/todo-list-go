package tasks_postgres_repository

import (
	"context"
	"fmt"

	domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"
	core_postgres_pool "github.com/dmitriymitin/todo-list-go/internal/core/repository/postgres/pool"
)

func (r *TasksRepository) GetTasks(ctx context.Context, limit int64, offset int64, authorId *int64) ([]domain_task.Task, int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOptTimeout())
	defer cancel()

	tx, err := r.pool.BeginTx(ctx, core_postgres_pool.TxOptions{
		IsoLevel:   core_postgres_pool.RepeatableRead,
		AccessMode: core_postgres_pool.ReadOnly,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("begin get tasks transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	const filteredTasks = `
	FROM todoapp.tasks t
	JOIN todoapp.users u ON u.id = t.author_id 
	WHERE ($1::bigint IS NULL OR t.author_id = $1)
	`

	queryCount := `
	SELECT COUNT(*) as total_count
	` + filteredTasks

	var totalCount int
	if err := tx.QueryRow(ctx, queryCount, authorId).Scan(&totalCount); err != nil {
		return nil, 0, fmt.Errorf("get tasks count: %w", err)
	}

	query := `
	SELECT t.id, t.row_version, t.title, t.description, t.created_at, t.completed_at,
	t.author_id, u.full_name as author_full_name
	` + filteredTasks + `
	ORDER BY t.id
	LIMIT $2 OFFSET $3;
	`

	rows, err := tx.Query(ctx, query, authorId, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("get tasks query: %w", err)
	}

	models, err := core_postgres_pool.CollectRows(
		rows,
		core_postgres_pool.RowToStructByName[taskModel],
	)
	if err != nil {
		return nil, 0, fmt.Errorf("get tasks row: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, 0, fmt.Errorf("commit get tasks transaction: %w", err)
	}

	domains := make([]domain_task.Task, 0, len(models))
	for _, model := range models {
		domains = append(domains, model.toDomain())
	}

	return domains, totalCount, nil
}
