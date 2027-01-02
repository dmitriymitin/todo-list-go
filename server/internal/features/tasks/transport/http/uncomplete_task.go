package tasks_transport_http

import (
	"net/http"

	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_request "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/request"
	core_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
)

func (h *TasksHTTPHandler) unCompleteTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHandler(log, rw)

	taskId, err := core_http_request.ParsePathID(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "invalid task id")
		return
	}

	if err := h.tasksService.UnCompleteTask(ctx, taskId); err != nil {
		responseHandler.ErrorResponse(err, "failed to uncomplete task")
		return
	}

	responseHandler.NoContentResponse()
}
