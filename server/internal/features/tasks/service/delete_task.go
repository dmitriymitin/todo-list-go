package tasks_service

import (
	"context"
	"fmt"
)

func (s *TasksService) DeleteTask(ctx context.Context, taskId int64) error {
	if err := s.tasksRepository.DeleteTask(ctx, taskId); err != nil {
		return fmt.Errorf("delete task by repository: %w", err)
	}

	return nil
}
