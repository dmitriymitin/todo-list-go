package tasks_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"
	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
	core_postgres_pool "github.com/dmitriymitin/todo-list-go/internal/core/repository/postgres/pool"
)

func (r *TasksRepository) PatchTask(
	ctx context.Context,
	taskId int64,
	rowVersion int64,
	taskPatch domain_task.TaskPatch,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOptTimeout())
	defer cancel()

	query := `
	UPDATE todoapp.tasks 
	SET title = CASE WHEN $3 THEN $4 ELSE title END,
		description = CASE WHEN $5 THEN $6 ELSE description END,
		author_id = CASE WHEN $7 THEN $8 ELSE author_id END,
		completed_at = CASE WHEN $9 THEN $10 ELSE completed_at END,
		row_version = row_version + 1
	WHERE id = $1 and row_version = $2
	`

	description := ""
	if taskPatch.Description.Value != nil {
		description = *taskPatch.Description.Value
	}
	cmdTag, err := r.pool.Exec(
		ctx, query,
		taskId, rowVersion,
		taskPatch.Title.Present, taskPatch.Title.Value,
		taskPatch.Description.Present, description,
		taskPatch.AuthorID.Present, taskPatch.AuthorID.Value,
		taskPatch.CompletedAt.Present, taskPatch.CompletedAt.Value,
	)
	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrTasksAuthorForeignKeyViolation) {
			return fmt.Errorf("task author not found: %w", core_errors.ErrNotFound)
		}

		if errors.Is(err, core_postgres_pool.ErrTasksCompletedAtCheckViolation) {
			return fmt.Errorf("failed check `completed_at`: %w", core_errors.ErrInvalidArgument)
		}

		return fmt.Errorf("exec query: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf(
			"task with id='%d' concurrently accessed: %w",
			taskId,
			core_errors.ErrConflict,
		)
	}

	return nil
}
