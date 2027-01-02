package tasks_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"
	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
	core_postgres_pool "github.com/dmitriymitin/todo-list-go/internal/core/repository/postgres/pool"
)

func (r *TasksRepository) GetTask(ctx context.Context, taskId int64) (domain_task.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOptTimeout())
	defer cancel()

	query := `
	SELECT t.id, t.row_version, t.title, t.description, t.created_at, t.completed_at,
	t.author_id, u.full_name as author_full_name
	FROM todoapp.tasks t
	JOIN todoapp.users u ON u.id = t.author_id
	WHERE t.id = $1;
	`

	rows, err := r.pool.Query(ctx, query, taskId)
	if err != nil {
		return domain_task.Task{}, fmt.Errorf("get task query: %w", err)
	}

	model, err := core_postgres_pool.CollectExactlyOneRow(
		rows,
		core_postgres_pool.RowToStructByName[taskModel],
	)
	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain_task.Task{}, fmt.Errorf("task with id %d: %w", taskId, core_errors.ErrNotFound)
		}

		return domain_task.Task{}, fmt.Errorf("collect task: %w", err)
	}

	return model.toDomain(), nil
}
