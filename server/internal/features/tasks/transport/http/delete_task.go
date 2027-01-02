package tasks_transport_http

import (
	"fmt"
	"net/http"

	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_request "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/request"
	core_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
)

func (h *TasksHTTPHandler) deleteTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHandler(log, rw)

	log.Debug("invoke DeleteTask handler")

	taskId, err := core_http_request.ParsePathID(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "invalid task id")
		return
	}

	if err := h.tasksService.DeleteTask(ctx, taskId); err != nil {
		responseHandler.ErrorResponse(err, fmt.Sprintf("failed delete task %d", taskId))
		return
	}

	responseHandler.NoContentResponse()
}
