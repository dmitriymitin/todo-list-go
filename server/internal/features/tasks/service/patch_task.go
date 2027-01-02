package tasks_service

import (
	"context"
	"fmt"

	domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"
)

func (s *TasksService) PatchTask(
	ctx context.Context,
	taskId int64,
	rowVersion int64,
	taskPatch domain_task.TaskPatch,
) error {
	if err := taskPatch.Validate(); err != nil {
		return fmt.Errorf("patch task validate: %w", err)
	}

	if err := s.tasksRepository.PatchTask(ctx, taskId, rowVersion, taskPatch); err != nil {
		return fmt.Errorf("patch task by repository: %w", err)
	}

	return nil
}
