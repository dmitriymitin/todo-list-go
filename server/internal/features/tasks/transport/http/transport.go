package tasks_transport_http

import (
	"context"

	domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"
	core_http_server "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/server"
)

type TasksHTTPHandler struct {
	tasksService TasksService
}

type TasksService interface {
	CreateTask(ctx context.Context, task domain_task.TaskCreate) (int64, error)
	GetTasks(ctx context.Context, limit *int64, offset *int64, authorId *int64) ([]domain_task.Task, int, error)
}

func NewHandler(tasksService TasksService) *TasksHTTPHandler {
	return &TasksHTTPHandler{tasksService: tasksService}
}

func (h *TasksHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Pattern: "POST /tasks",
			Handler: h.createTask,
		},
		{
			Pattern: "GET /tasks",
			Handler: h.getTasks,
		},
	}
}
