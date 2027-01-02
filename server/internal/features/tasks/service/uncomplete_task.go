package tasks_service

import (
	"context"
	"fmt"
)

func (s *TasksService) UnCompleteTask(ctx context.Context, taskId int64) error {
	if err := s.tasksRepository.SetTaskCompleted(ctx, taskId, false); err != nil {
		return fmt.Errorf("un complete task by repository: %w", err)
	}

	return nil
}
