package tasks_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
	core_postgres_pool "github.com/dmitriymitin/todo-list-go/internal/core/repository/postgres/pool"
)

func (r *TasksRepository) SetTaskCompletedAt(ctx context.Context, taskId int64, completedAt *time.Time) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOptTimeout())
	defer cancel()

	query := `
	UPDATE todoapp.tasks
	SET completed_at = $2, 
	    row_version=row_version + 1 
	WHERE id = $1;
	`

	cmdTag, err := r.pool.Exec(ctx, query, taskId, completedAt)
	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrTasksCompletedAtCheckViolation) {
			return fmt.Errorf("failed to check completed at: %w", core_errors.ErrInvalidArgument)
		}

		return fmt.Errorf("exec query: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("task no found with id %d: %w", taskId, core_errors.ErrNotFound)
	}

	return nil
}
