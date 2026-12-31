package tasks_service

import (
	"context"
	"fmt"

	domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"
)

func (s *TasksService) CreateTask(ctx context.Context, task domain_task.TaskCreate) (int64, error) {
	if err := task.Validate(); err != nil {
		return 0, fmt.Errorf("create task validate: %w", err)
	}

	taskId, err := s.tasksRepository.CreateTask(ctx, task)
	if err != nil {
		return 0, fmt.Errorf("create task by repository: %w", err)
	}

	return taskId, nil
}
