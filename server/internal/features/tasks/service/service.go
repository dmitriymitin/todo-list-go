package tasks_service

import (
	"context"

	domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"
)

type TasksService struct {
	tasksRepository TasksRepository
}

type TasksRepository interface {
	CreateTask(ctx context.Context, task domain_task.TaskCreate) (int64, error)
}

func New(tasksRepository TasksRepository) *TasksService {
	return &TasksService{
		tasksRepository: tasksRepository,
	}
}
