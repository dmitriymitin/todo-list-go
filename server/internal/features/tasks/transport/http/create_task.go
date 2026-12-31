package tasks_transport_http

import (
	"net/http"

	domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"
	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_request "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/request"
	core_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
)

const (
	defaultDescription = ""
)

type CreateTaskRequest struct {
	Tittle      string  `json:"title"`
	Description *string `json:"description"`
	AuthorID    int64   `json:"author_id"`
}

type CreateTaskResponse struct {
	ID int64 `json:"id"`
}

func (h *TasksHTTPHandler) CreateTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHandler(log, rw)

	log.Debug("invoke CreateTask handler")

	var req CreateTaskRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate create task request")
		return
	}

	taskId, err := h.tasksService.CreateTask(ctx, domainFromCreateTaskDTO(req))
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create task")
		return
	}

	response := CreateTaskResponse{
		ID: taskId,
	}
	responseHandler.JsonResponse(response, http.StatusOK)
}

func domainFromCreateTaskDTO(dto CreateTaskRequest) domain_task.TaskCreate {
	return domain_task.TaskCreate{
		Title:       dto.Tittle,
		Description: dto.Description,
		AuthorID:    dto.AuthorID,
	}
}
