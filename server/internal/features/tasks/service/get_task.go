package tasks_service

import (
	"context"
	"fmt"

	domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"
)

func (s *TasksService) GetTask(ctx context.Context, taskId int64) (domain_task.Task, error) {
	domain, err := s.tasksRepository.GetTask(ctx, taskId)
	if err != nil {
		return domain_task.Task{}, fmt.Errorf("get task by repository: %w", err)
	}

	return domain, nil
}
