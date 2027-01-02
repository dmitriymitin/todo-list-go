package tasks_service

import (
	"context"
	"time"

	domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"
)

type TasksService struct {
	tasksRepository TasksRepository
}

type TasksRepository interface {
	CreateTask(ctx context.Context, task domain_task.TaskCreate) (int64, error)
	GetTasks(ctx context.Context, limit int64, offset int64, authorId *int64) ([]domain_task.Task, int, error)
	GetTask(ctx context.Context, taskId int64) (domain_task.Task, error)
	DeleteTask(ctx context.Context, taskId int64) error
	PatchTask(ctx context.Context, taskId int64, rowVersion int64, patch domain_task.TaskPatch) error

	SetTaskCompletedAt(ctx context.Context, taskId int64, completedAt *time.Time) error
}

func New(tasksRepository TasksRepository) *TasksService {
	return &TasksService{
		tasksRepository: tasksRepository,
	}
}
