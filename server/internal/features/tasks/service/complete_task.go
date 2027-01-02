package tasks_service

import (
	"context"
	"fmt"
)

func (s *TasksService) CompleteTask(ctx context.Context, taskId int64) error {
	if err := s.tasksRepository.SetTaskCompleted(ctx, taskId, true); err != nil {
		return fmt.Errorf("complete task by repository: %w", err)
	}

	return nil
}
