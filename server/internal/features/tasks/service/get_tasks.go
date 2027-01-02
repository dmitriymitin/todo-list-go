package tasks_service

import (
	"context"
	"fmt"

	domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"
	core_service_pagination "github.com/dmitriymitin/todo-list-go/internal/core/service"
)

const (
	MaxTasksLimit      int64 = 100
	DefaultTasksOffset int64 = 0
)

func (s *TasksService) GetTasks(
	ctx context.Context,
	limitArg *int64,
	offsetArg *int64,
	authorId *int64,
) ([]domain_task.Task, int, error) {
	limit, offset, err := core_service_pagination.NormalizeLimitOffset(
		limitArg,
		offsetArg,
		MaxTasksLimit,
		DefaultTasksOffset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("normalize limit offset: %w", err)
	}

	domains, totalCount, err := s.tasksRepository.GetTasks(ctx, limit, offset, authorId)
	if err != nil {
		return nil, 0, fmt.Errorf("get tasks by repository: %w", err)
	}

	return domains, totalCount, nil
}
