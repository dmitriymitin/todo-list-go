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
	GetTask(ctx context.Context, taskId int64) (domain_task.Task, error)

	DeleteTask(ctx context.Context, taskId int64) error

	PatchTask(ctx context.Context, taskId int64, rowVersion int64, task domain_task.TaskPatch) error
	CompleteTask(ctx context.Context, taskId int64) error
	UnCompleteTask(ctx context.Context, taskId int64) error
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
		{
			Pattern: "GET /tasks/{id}",
			Handler: h.getTask,
		},
		{
			Pattern: "DELETE /tasks/{id}",
			Handler: h.deleteTask,
		},
		{
			Pattern: "PATCH /tasks/{id}",
			Handler: h.patchTask,
		},
		{
			Pattern: "PATCH /tasks/{id}/complete",
			Handler: h.completeTask,
		},
		{
			Pattern: "PATCH /tasks/{id}/uncomplete",
			Handler: h.unCompleteTask,
		},
	}
}
