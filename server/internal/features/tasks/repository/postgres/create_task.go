package tasks_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"
	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
	core_postgres_pool "github.com/dmitriymitin/todo-list-go/internal/core/repository/postgres/pool"
)

func (r *TasksRepository) CreateTask(ctx context.Context, task domain_task.TaskCreate) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOptTimeout())
	defer cancel()

	query := `
	INSERT INTO todoapp.tasks (author_id, title, description)
	VALUES ($1, $2, $3)
	RETURNING id;
	`

	description := ""
	if task.Description != nil {
		description = *task.Description
	}
	row := r.pool.QueryRow(ctx, query, task.AuthorID, task.Title, description)

	var taskId int64
	err := row.Scan(&taskId)
	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrTasksAuthorForeignKeyViolation) {
			return 0, fmt.Errorf("author %d: %w", task.AuthorID, core_errors.ErrNotFound)
		}

		return 0, fmt.Errorf("scan task create: %w", err)
	}

	return taskId, err
}
