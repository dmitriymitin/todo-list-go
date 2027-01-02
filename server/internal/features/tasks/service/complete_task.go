package tasks_service

import (
	"context"
	"fmt"
	"time"
)

func (s *TasksService) CompleteTask(ctx context.Context, taskId int64) error {
	completedAt := time.Now()

	if err := s.tasksRepository.SetTaskCompletedAt(ctx, taskId, &completedAt); err != nil {
		return fmt.Errorf("complete task by repository: %w", err)
	}

	return nil
}
